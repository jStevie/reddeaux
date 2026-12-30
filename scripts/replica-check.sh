#!/bin/sh
# Proves multi-replica safety: stateless sessions, shared rate limits, and load without errors.
set -eu

a="${REPLICA_A_URL:-http://api:8080}"
b="${REPLICA_B_URL:-http://api-replica:8080}"
cookie="/tmp/reddeaux-replica-cookie"
requests="${LOAD_REQUESTS:-400}"
concurrency="${LOAD_CONCURRENCY:-20}"

for url in "$a" "$b"; do
  curl --retry 40 --retry-delay 2 --retry-connrefused -fsS "${url}/readyz" >/dev/null
done

# A session created on replica A must be valid on replica B (Redis-backed, no sticky state).
curl -fsS -c "${cookie}" -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"correct-horse-battery"}' "${a}/api/v1/auth/login" >/dev/null
token="$(awk '$6 == "reddeaux_session" {print $7}' "${cookie}")"
test -n "${token}"
curl -fsS -H "Cookie: reddeaux_session=${token}" "${b}/api/v1/auth/me" | grep -q '"platform_admin"'

# Load: every response must be 200 across both replicas.
tmp="$(mktemp)"
i=0
while [ "$i" -lt "$requests" ]; do
  if [ $((i % 2)) -eq 0 ]; then echo "${a}/api/v1/posts?sort=hot"; else echo "${b}/api/v1/posts?sort=new"; fi
  i=$((i + 1))
done | xargs -P "${concurrency}" -I{} curl -s -o /dev/null -w '%{http_code}\n' {} >"${tmp}"
total="$(wc -l <"${tmp}")"
ok="$(grep -c '^200$' "${tmp}" || true)"
echo "load: ${ok}/${total} OK"
test "${total}" -eq "${requests}"
test "${ok}" -eq "${requests}"

# Rate-limit counters live in Redis: hitting alternating replicas must trip the shared 120/min search limit.
limited=0
n=0
while [ "$n" -lt 140 ]; do
  if [ $((n % 2)) -eq 0 ]; then target="$a"; else target="$b"; fi
  code="$(curl -s -o /dev/null -w '%{http_code}' "${target}/api/v1/search?q=welcome")"
  if [ "${code}" = "429" ]; then limited=$((limited + 1)); fi
  n=$((n + 1))
done
echo "rate limited: ${limited}"
test "${limited}" -ge 10

echo "replica check passed"
