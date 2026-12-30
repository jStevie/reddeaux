# Reddeaux Project Map

## Architecture

```text
.
|-- backend/
|   |-- api/openapi.yaml
|   |-- cmd/api/                 Graceful API process
|   |-- cmd/migrate/             Standalone migration command
|   |-- internal/config/         Validated runtime config
|   |-- internal/handler/        Chi routes and JSON handlers
|   |-- internal/models/         Contract/domain types
|   |-- internal/provider/       Database and cache adapters
|   |-- internal/repository/     Data access boundaries
|   |-- internal/service/        Application orchestration
|   `-- migrations/              Portable embedded SQL
|-- frontend/
|   |-- src/app/                 Next.js 15 App Router
|   |-- src/components/ui/       shadcn-compatible UI primitives
|   `-- src/lib/                 Shared UI utilities
|-- deploy/
|   |-- docker-compose.yml       sqlite, full, test, smoke profiles
|   `-- k8s/                     Deployments, Services, HPA, PVC, Ingress
|-- Makefile                     Docker-only gauntlet commands
`-- PROJECT_MAP.md               Compressed living checkpoint
```

## Milestones

- ✅ **Milestone 1:** Monorepo, OpenAPI health API, dual DB/cache providers, distributed locks, migrations, Docker/K8s topology, and both profile smoke tests verified (`7549cab`).
- ✅ **Milestone 2:** Local/OIDC/GitHub/ecosystem auth, PKCE/state/nonce cookies, Redis sessions, RBAC, encrypted admin settings, seed-admin, and login/admin UI verified (`HEAD`).
- ✅ **Milestone 3:** Dynamic prefixes, communities/rules/membership/flairs, validated media uploads, and local/S3/R2/MinIO providers verified (`HEAD`).
- ✅ **Milestone 4:** Text/link/gallery posts, safe OpenGraph previews, race-safe votes, Hot/New/Top/Controversial feeds, Markdown UI, and distributed hot-score jobs verified (`HEAD`).
- ✅ **Milestone 5:** Recursive-CTE nested comments (5000-row cap), race-safe comment votes, optimistic voting UI, escaped global search, and per-IP rate limits verified on both profiles (`HEAD`).
- ✅ **Milestone 6:** Reports, mod queue/log, remove/restore/lock, reply/removal notifications, configurable DMs (feature.chat, chat.dm_policy, chat.max_message_length), inbox UI verified on both profiles (HEAD).
- ✅ **Milestone 7:** Security headers, 1 MiB body cap, TRUST_PROXY-gated client IP, seed-demo, two-replica session/lock/rate-limit/load check, K8s PDB and topology spread verified on both profiles (HEAD).

## Active checkpoint: complete

All seven milestones are verified. Remaining work is operational (real secrets, TLS, backups).

### Tried & rejected

- Always-on RealIP was rejected by Auditor (spoofed X-Forwarded-For bypassed rate limits); now gated by TRUST_PROXY.
- Per-host cookie jar in the replica check was a test artifact, not a session bug; the token is passed explicitly.
- Aliasing the replica as the 'api' alias was rejected by Critic: random DNS balancing makes the check non-deterministic.
- Unbounded JSON bodies were rejected by Auditor; capped globally with a media exemption.

## Verified commands

```sh
docker compose -f deploy/docker-compose.yml --profile sqlite --profile full --profile test build
docker compose -f deploy/docker-compose.yml --profile test run --rm backend go test ./...
docker compose -f deploy/docker-compose.yml --profile test run --rm frontend npm run build
docker compose -f deploy/docker-compose.yml --profile sqlite up -d
docker compose -f deploy/docker-compose.yml --profile sqlite --profile smoke run --rm smoke \
  "curl -fsS http://api:8080/healthz && curl -fsS http://api:8080/readyz && curl -fsS http://api:8080/api/v1/system/status"
docker compose -f deploy/docker-compose.yml --profile full up -d
docker compose -f deploy/docker-compose.yml --profile full --profile smoke run --rm smoke \
  "curl -fsS http://api:8080/healthz && curl -fsS http://api:8080/readyz && curl -fsS http://api:8080/api/v1/system/status"
docker compose -f deploy/docker-compose.yml --profile sqlite --profile full --profile test --profile smoke down -v --remove-orphans
```

Windows user-scoped Docker Desktop CLI:

```powershell
$env:Path += ";$env:LOCALAPPDATA\Programs\DockerDesktop\resources\bin"
```

## Handoff

- Exact next task: none queued. Host has no make; run the Docker commands above directly (replica-check is in the Makefile). Smoke needs a seeded admin (make smoke-* seeds it).
- Secrets: copy `deploy/k8s/secret.example.yaml`, replace every `CHANGE_ME`, and keep the real file untracked.
- SQLite/memory are single-node choices only; production uses Postgres and password-protected Redis.
- Known limitation: MinIO is present for the full local topology; the application storage provider arrives in Milestone 3.
- K8s apply order is documented in [README.md](README.md).
