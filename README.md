# Reddeaux

Reddeaux is a modular, stateless, Kubernetes-ready community platform. The repository is organized as a Next.js frontend, Go API, and deployment manifests.

## Prerequisites

- Docker Desktop or a Docker Engine with the Compose plugin
- Git

All builds, migrations, tests, and smoke checks run in containers. No host Go, Node.js, PostgreSQL, or Redis installation is required.

On Windows, if Docker Desktop is installed per-user and `docker` is not already on `PATH`, use:

```powershell
$env:Path += ";$env:LOCALAPPDATA\Programs\DockerDesktop\resources\bin"
```

## Local SQLite profile

```sh
docker compose -f deploy/docker-compose.yml --profile sqlite up --build -d
docker compose -f deploy/docker-compose.yml --profile sqlite --profile smoke run --rm smoke \
  "curl --retry 20 --retry-delay 2 --retry-connrefused -fsS http://api:8080/readyz"
```

The SQLite profile runs only the API, frontend, and a volume-backed SQLite database with the in-memory cache provider.

## Full production-like profile

```sh
docker compose -f deploy/docker-compose.yml --profile full up --build -d
docker compose -f deploy/docker-compose.yml --profile full --profile smoke run --rm smoke \
  "curl --retry 20 --retry-delay 2 --retry-connrefused -fsS http://api:8080/readyz"
```

The full profile includes PostgreSQL 16, Redis 7, and MinIO.

## Verification

```sh
make build
make test
docker compose -f deploy/docker-compose.yml --profile sqlite up --build -d
make smoke-sqlite
docker compose -f deploy/docker-compose.yml --profile full up --build -d
make smoke-full
make down
```

## First platform administrator

Create the initial `platform_admin` after starting the SQLite profile:

```sh
ADMIN_EMAIL=admin@example.com \
ADMIN_USERNAME=platform_admin \
ADMIN_DISPLAY_NAME="Platform Admin" \
ADMIN_PASSWORD='replace-with-a-long-unique-password' \
make seed-admin
```

## Communities and media

Community and user URL prefixes are live settings under `/admin/settings` (`r/` and `u/` by default). The catch-all Next.js route resolves the current prefixes without a rebuild, while the API enforces the same values.

Media is validated from file bytes and stored through the selected `local`, `s3`, `r2`, or `minio` provider. The full profile can upload to MinIO after an administrator configures `storage.driver`, endpoint, bucket, and encrypted access keys.

## Posts and feeds

The home feed supports Hot, New, Top, and Controversial ranking, time filters, Card/Compact modes, text/link/gallery posts, safe Markdown rendering, and optimistic voting. Link previews use public-IP-only fetching with redirect and DNS validation.

## Moderation, inbox, and chat

Members can report posts and comments (once per target, 20/hour). Community moderators get a queue and mod log at `/mod/<slug>`, can dismiss or remove reported content, and can remove/restore/lock/unlock posts; every action is logged and authors are notified. Replies and removals land in `/inbox`. Direct messages are controlled by admin settings `feature.chat`, `chat.dm_policy` (`everyone` or `shared_community`), and `chat.max_message_length`.

## Hardening, replicas, and demo data

The API sets security headers, caps JSON bodies at 1 MiB (uploads keep their own limit), and only trusts `X-Forwarded-For`/`X-Real-IP` when `TRUST_PROXY=true` (set in the K8s ConfigMap; the ingress must overwrite `X-Real-IP`). Kubernetes runs at least two backend replicas with a PodDisruptionBudget and hostname topology spread; sessions, rate limits, and the hot-score job lock live in Redis, so replicas are interchangeable.

- `make replica-check` starts a second API replica on the full profile and verifies cross-replica sessions, a 400-request load run with zero errors, and shared rate limits.
- `make seed-demo` (after `make seed-admin`, with `ADMIN_EMAIL` set) idempotently creates a `welcome` community with rules and two posts.

The API exposes `GET /healthz`, `GET /readyz`, and `GET /api/v1/system/status`.

## Kubernetes

Copy `deploy/k8s/secret.example.yaml` to a non-versioned secret manifest and replace every `CHANGE_ME` value, then apply the namespace and resources in dependency order. The backend HPA requires a metrics server, and the ingress references the `community-tls` TLS secret.

See [PROJECT_MAP.md](PROJECT_MAP.md) for architecture, milestones, and exact handoff notes.
