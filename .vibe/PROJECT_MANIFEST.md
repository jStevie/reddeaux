# Project Manifest

## Identity

- **Purpose:** Reddeaux is a community platform with a Next.js frontend, Go API, and deployment manifests (`README.md`, `PROJECT_MAP.md`).
- **Scale tier:** UNVERIFIED; owner has not specified niche, growth, or enterprise.
- **Primary users:** Community members and platform administrators (`README.md`); deployment audience UNVERIFIED.
- **Status:** Active development; Milestone 5 is uncommitted and awaiting verification (`PROJECT_MAP.md`).

## Commands

Commands below are documented in `README.md` and `Makefile`; they were not run during adoption. Wrap Docker and other heavy commands with `scripts/heavy-run.sh` or `scripts/heavy-run.ps1`.

| Task | Command |
| --- | --- |
| Install/build images | `sh scripts/heavy-run.sh make install` |
| Configure | Copy `.env.example` to `.env` and replace placeholders as appropriate; deployment-specific requirements are UNVERIFIED. |
| Validate | `.vibe/smoke.sh` is the unconfigured template and intentionally exits nonzero; configure it before using it as a gate. |
| Test | `sh scripts/heavy-run.sh make test` |
| Build | `sh scripts/heavy-run.sh make build` |
| Run SQLite | `sh scripts/heavy-run.sh docker compose -f deploy/docker-compose.yml --profile sqlite up --build` |
| Smoke SQLite | After starting SQLite: `sh scripts/heavy-run.sh make smoke-sqlite` |
| Smoke full | After starting full profile: `sh scripts/heavy-run.sh make smoke-full` |
| Troubleshoot | `docker compose -f deploy/docker-compose.yml ps`; running services and readiness remain UNVERIFIED. |

`make down` removes Compose volumes (`Makefile`); do not run it without considering local data.

## Environment

- `.env.example` exists; completeness for every deployment is UNVERIFIED.
- `backend/internal/config/config.go:Load` validates selected configuration and `backend/cmd/api/main.go:main` exits on configuration errors; comprehensive fail-loud behavior is UNVERIFIED.
- Keep real secrets outside version control. Compose defaults are for local use (`deploy/docker-compose.yml`); production secret configuration is UNVERIFIED.

## Architecture Map

| Area | Entry point | Responsibility | Dependencies |
| --- | --- | --- | --- |
| UI | `frontend/src/app/` | Next.js App Router | React, API |
| API | `backend/cmd/api/main.go` | Configure and start HTTP service | Go, database, cache |
| Routing | `backend/internal/handler/router.go:NewRouter` | API routing and middleware | Chi, application services |
| Persistence | `backend/internal/repository/`, `backend/migrations/` | Data access and embedded migrations | SQLite or PostgreSQL |
| Deployment | `deploy/docker-compose.yml`, `deploy/k8s/` | Local profiles and Kubernetes resources | Docker, Kubernetes |

## Project Instruction Sources

| Path | Scope | Owner | Notes |
| --- | --- | --- | --- |
| `README.md` | Repository | Project | Architecture, local operation, verification, deployment. |
| `PROJECT_MAP.md` | Repository | Project | Architecture, milestone status, handoff and existing work. |
| `Makefile` | Repository | Project | Documented container build, test, smoke and cleanup commands. |
| `AGENTS.md` | Repository | Playbook | Installed Vibe pointer; no pre-existing root instruction file was found. |
| `.vibe/AGENTS.md` | Repository | Playbook | Vibe workflow and gradual conformance. |
| `.github/agents/`, `.github/prompts/` | Copilot | Playbook | Canonical Copilot copies installed during adoption. |

Pre-adoption inventory found no project-owned `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `.cursorrules`, `.windsurfrules`, `CONTRIBUTING.md`, or Copilot instruction/config files outside excluded generated/dependency directories.

## Invariants

- Preserve existing project instructions and uncommitted work; no legacy-wide refactor during adoption.
- New or changed work must enforce server-side validation and authorization, document environment requirements, pin direct dependencies, and use backward-compatible expand-before-contract migrations; historical conformance is UNVERIFIED.
- `README.md` describes SQLite/memory as a local profile and PostgreSQL/Redis as the full profile; `PROJECT_MAP.md` notes SQLite/memory are single-node choices.

## Decisions and Risks

- Durable decisions and direct instruction conflicts: `.vibe/DECISIONS.md`.
- Rollback notes: No auth, secrets, or schema behavior was changed by adoption; existing uncommitted Milestone 5 changes include a migration and require their own review and rollback assessment.
- Known risks:
  - `PROJECT_MAP.md` reports Milestone 5's Docker gauntlet blocked by Docker Desktop engine startup; current engine state and all Milestone 5 checks are UNVERIFIED. Preserve the existing work and rerun the documented checks when available.
  - `frontend/package.json` has version ranges for multiple direct dependencies; the existing lockfile is present. Apply the pinning rule to new or changed dependencies rather than silently refactoring legacy dependencies.
  - No Git remote is configured; `origin/vibe` cannot be pushed until an appropriate remote is configured and publication is authorized.
  - `.vibe/smoke.sh` and `scripts/smoke.sh` remain canonical failing placeholders, not functional verification.

## Progress

| Date | Slice | Status | Evidence |
| --- | --- | --- | --- |
| 2026-12-29 | Vibe adoption | Local setup; application verification UNVERIFIED | Baseline `3bcdf42e911e837ad322c57336c11c9cc3b854f7`; `.vibe/CHECKPOINTS.md` and `.vibe/PROMPT_JOURNAL.md`. |
