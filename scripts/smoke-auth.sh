#!/bin/sh
set -eu

api_url="${API_URL:-http://api:8080}"
web_url="${WEB_URL:-http://web:3000}"
cookie="/tmp/reddeaux-cookie"

curl --retry 40 --retry-delay 2 --retry-connrefused -fsS "${api_url}/healthz"
curl -fsS "${api_url}/readyz"
curl -fsS "${web_url}/login" >/dev/null

register_status="$(curl -sS -o /tmp/register.out -w '%{http_code}' \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","username":"user_one","displayName":"User","password":"correct-horse-battery"}' \
  "${api_url}/api/v1/auth/register")"
test "${register_status}" = "403"

curl -fsS -c "${cookie}" \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"correct-horse-battery"}' \
  "${api_url}/api/v1/auth/login"
curl -fsS -b "${cookie}" "${api_url}/api/v1/auth/me"
curl -fsS -b "${cookie}" "${api_url}/api/v1/admin/settings/"
curl -fsS -b "${cookie}" -X PATCH \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"settings":[{"key":"branding.name","value":"Milestone Two"},{"key":"auth.oidc.client_secret","value":"encrypted-value"}]}' \
  "${api_url}/api/v1/admin/settings/"
curl -fsS -b "${cookie}" "${api_url}/api/v1/admin/settings/" |
  grep -q '"value":"configured"'

curl -fsS -b "${cookie}" -X PATCH \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"settings":[{"key":"routing.community_prefix","value":"c"},{"key":"routing.user_prefix","value":"@"}]}' \
  "${api_url}/api/v1/admin/settings/"
curl -fsS "${api_url}/api/v1/routing" | grep -q '"communityPrefix":"c"'

curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"slug":"smoke_space","name":"Smoke Space","description":"Automated smoke community","visibility":"public","rules":[{"title":"Be kind","description":"Respect other members."}]}' \
  "${api_url}/api/v1/communities"
curl -fsS "${api_url}/api/v1/c/smoke_space"
curl -fsS "${api_url}/api/v1/@platform_admin"
curl -fsS "${api_url}/api/v1/communities/smoke_space/rules" | grep -q '"title":"Be kind"'
curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"kind":"post","label":"News","color":"#2563eb","position":1}' \
  "${api_url}/api/v1/communities/smoke_space/flairs"
curl -fsS "${api_url}/api/v1/communities/smoke_space/flairs" | grep -q '"label":"News"'

post_json="$(curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"communitySlug":"smoke_space","postType":"text","title":"Smoke post","body":"A **Markdown** post."}' \
  "${api_url}/api/v1/posts")"
post_id="$(printf '%s' "${post_json}" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')"
curl -fsS "${api_url}/api/v1/posts?sort=hot&time=day&community=smoke_space" | grep -q "${post_id}"
curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"direction":1}' \
  "${api_url}/api/v1/posts/${post_id}/vote" | grep -q '"score":1'
curl -fsS "${api_url}/api/v1/posts/${post_id}" | grep -q '"title":"Smoke post"'
comment_json="$(curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"body":"First comment"}' \
  "${api_url}/api/v1/posts/${post_id}/comments")"
comment_id="$(printf '%s' "${comment_json}" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')"
curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d "{\"parentId\":\"${comment_id}\",\"body\":\"Nested reply\"}" \
  "${api_url}/api/v1/posts/${post_id}/comments" >/dev/null
curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"direction":1}' \
  "${api_url}/api/v1/comments/${comment_id}/vote" | grep -q '"score":1'
curl -fsS "${api_url}/api/v1/posts/${post_id}/comments" | grep -q '"body":"Nested reply"'
curl -fsS "${api_url}/api/v1/search?q=smoke" | grep -q '"type":"community"'

if [ "${SMOKE_STORAGE_DRIVER:-local}" = "minio" ]; then
  curl -fsS -b "${cookie}" -X PATCH \
    -H "Origin: http://localhost:3000" \
    -H "Content-Type: application/json" \
    -d '{"settings":[{"key":"storage.driver","value":"minio"},{"key":"storage.endpoint","value":"http://minio:9000"},{"key":"storage.bucket","value":"reddeaux-smoke"},{"key":"storage.access_key","value":"reddeaux"},{"key":"storage.secret_key","value":"reddeaux-local"}]}' \
    "${api_url}/api/v1/admin/settings/"
fi

printf '\211PNG\r\n\032\n' > /tmp/smoke.png
upload="$(curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -F "file=@/tmp/smoke.png;type=image/png" \
  "${api_url}/api/v1/media")"
media_url="$(printf '%s' "${upload}" | sed -n 's/.*"url":"\([^"]*\)".*/\1/p' | sed 's/\\u0026/\&/g')"
media_key="$(printf '%s' "${upload}" | sed -n 's/.*"key":"\([^"]*\)".*/\1/p')"
case "${media_url}" in
  http://*|https://*) curl -fsS "${media_url}" >/dev/null ;;
  *) curl -fsS "${api_url}${media_url}" >/dev/null ;;
esac
curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d "{\"communitySlug\":\"smoke_space\",\"postType\":\"gallery\",\"title\":\"Smoke gallery\",\"media\":[{\"storageKey\":\"${media_key}\",\"url\":\"/ignored\",\"contentType\":\"image/png\",\"position\":0}]}" \
  "${api_url}/api/v1/posts" >/dev/null

# Milestone 6: reports, moderation, inbox, and direct messages with a second user.
reporter_cookie="/tmp/reddeaux-reporter-cookie"
set_registration() {
  curl -fsS -b "${cookie}" -X PATCH \
    -H "Origin: http://localhost:3000" \
    -H "Content-Type: application/json" \
    -d "{\"settings\":[{\"key\":\"auth.public_registration\",\"value\":\"$1\"}]}" \
    "${api_url}/api/v1/admin/settings/" >/dev/null
}
set_registration true
curl -fsS -c "${reporter_cookie}" \
  -H "Content-Type: application/json" \
  -d '{"email":"reporter@example.com","username":"reporter_one","displayName":"Reporter","password":"correct-horse-battery"}' \
  "${api_url}/api/v1/auth/register" >/dev/null
set_registration false

curl -fsS -b "${reporter_cookie}" -X POST -H "Origin: http://localhost:3000" \
  "${api_url}/api/v1/communities/smoke_space/join" >/dev/null
curl -fsS -b "${reporter_cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"reason":"spam","details":"smoke report"}' \
  "${api_url}/api/v1/posts/${post_id}/report" >/dev/null
duplicate_status="$(curl -sS -o /dev/null -w '%{http_code}' -b "${reporter_cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"reason":"spam"}' \
  "${api_url}/api/v1/posts/${post_id}/report")"
test "${duplicate_status}" = "409"
queue_status="$(curl -sS -o /dev/null -w '%{http_code}' -b "${reporter_cookie}" "${api_url}/api/v1/communities/smoke_space/reports")"
test "${queue_status}" = "403"

report_id="$(curl -fsS -b "${cookie}" "${api_url}/api/v1/communities/smoke_space/reports" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p')"
test -n "${report_id}"
curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"action":"dismiss","note":"smoke"}' \
  "${api_url}/api/v1/communities/smoke_space/reports/${report_id}/resolve" >/dev/null
curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{}' \
  "${api_url}/api/v1/moderation/posts/${post_id}/lock" >/dev/null
locked_status="$(curl -sS -o /dev/null -w '%{http_code}' -b "${reporter_cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"body":"blocked"}' \
  "${api_url}/api/v1/posts/${post_id}/comments")"
test "${locked_status}" = "403"
curl -fsS -b "${cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{}' \
  "${api_url}/api/v1/moderation/posts/${post_id}/remove" >/dev/null
removed_status="$(curl -sS -o /dev/null -w '%{http_code}' "${api_url}/api/v1/posts/${post_id}")"
test "${removed_status}" = "404"
curl -fsS -b "${cookie}" "${api_url}/api/v1/communities/smoke_space/modlog" | grep -q '"action":"remove"'

curl -fsS -b "${reporter_cookie}" \
  -H "Origin: http://localhost:3000" \
  -H "Content-Type: application/json" \
  -d '{"recipient":"platform_admin","body":"hello from the smoke test"}' \
  "${api_url}/api/v1/messages/" >/dev/null
curl -fsS -b "${cookie}" "${api_url}/api/v1/inbox/unread-count" | grep -q '"messages":1'
curl -fsS -b "${cookie}" "${api_url}/api/v1/messages/" | grep -q '"peerUsername":"reporter_one"'
curl -fsS -b "${cookie}" "${api_url}/api/v1/messages/reporter_one" | grep -q 'hello from the smoke test'
curl -fsS -b "${cookie}" "${api_url}/api/v1/inbox/unread-count" | grep -q '"messages":0'

# Milestone 7: hardening headers and seeded demo data.
curl -fsSI "${api_url}/healthz" | grep -qi '^x-content-type-options: nosniff'
curl -fsSI "${api_url}/healthz" | grep -qi '^x-frame-options: DENY'
curl -fsS "${api_url}/api/v1/communities/welcome" | grep -q '"slug":"welcome"'
curl -fsS "${api_url}/api/v1/posts?community=welcome" | grep -q 'Welcome to Reddeaux'
