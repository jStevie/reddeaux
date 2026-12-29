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
- ⏳ Milestone 5: Nested comments, optimistic voting, and global search.
- ⏳ Milestone 6: Moderation, reports, inbox, and configurable chat/DM.
- ⏳ Milestone 7: Hardening, replica lock/load checks, seed CLI, and final polish.

## Active checkpoint: Milestone 5

Status: not started. Begin with portable nested-comment/vote schemas, a recursive-CTE read model, and debounced multi-entity search.

### Tried & rejected

- None yet.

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

- Exact next task: implement Milestone 5 comment trees, optimistic voting, and global search without weakening the Docker gauntlet.
- Secrets: copy `deploy/k8s/secret.example.yaml`, replace every `CHANGE_ME`, and keep the real file untracked.
- SQLite/memory are single-node choices only; production uses Postgres and password-protected Redis.
- Known limitation: MinIO is present for the full local topology; the application storage provider arrives in Milestone 3.
- K8s apply order is documented in [README.md](README.md).
