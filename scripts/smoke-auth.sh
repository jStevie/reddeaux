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
