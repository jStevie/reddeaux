# Prompt Journal

Append-only, session-independent handoff log. Do not rewrite prior entries.

## Entry: 2026-12-29 -- Adopt Existing Repository

- **Intent:** Install the canonical playbook on persistent `vibe` without disturbing existing project work.
- **Acceptance:** Given an existing repository, when adopting, preserve project instructions and dirty work, install portable templates and Copilot copies, and document the verified baseline.
- **Changes:** Created `vibe` at `3bcdf42e911e837ad322c57336c11c9cc3b854f7`; copied templates, root pointer, Copilot agents/prompts, and missing smoke/heavy helpers from playbook `main` at `bc5c189bd06781bb62b83dbe72fcb74bd5bf05d7`; populated manifest and checkpoint.
- **Verification:** Pre-flight `git status --short --branch`, `git diff --name-only --diff-filter=U`, instruction inventory, and untracked secret-pattern scan found no conflicts, project instruction files, or suspected secrets. PowerShell `Get-FileHash` comparison matched 22 canonical copies. With `$p` set to the session's canonical clone, `git diff --no-index --quiet "$p\agents" .github\agents` and `git diff --no-index --quiet "$p\prompts" .github\prompts` each exited 0; `git check-ignore -q .vibe\captures\example.png` exited 0; `git branch --show-current` returned `vibe`. Application build/test/smoke UNVERIFIED; documented Milestone 5 work predates adoption.
- **Open loops:** No Git remote is configured. Scale tier and deployment audience are UNVERIFIED; smoke templates intentionally fail until configured. The existing Milestone 5 Docker gauntlet remains unverified.
- **Rollback:** No application, auth, secrets, or schema behavior was changed by adoption; preserve pre-existing uncommitted work.

## Entry: YYYY-MM-DD -- Short Task Title

- **Intent:** What outcome was attempted.
- **Acceptance:** Given/When/Then criteria.
- **Changes:** Important files and behavior.
- **Verification:** Exact command and outcome, or `UNVERIFIED` with reason.
- **Open loops:** Blockers, risks, follow-ups.
- **Rollback:** Required notes for auth, secrets, or schema changes; otherwise `Not applicable`.

## Rotation Rule

At approximately 200 lines, move older entries to `PROMPT_JOURNAL_ARCHIVE-YYYYMM.md`, keep the newest relevant entries here, and add the archive filename below. Never delete history.

## Archives

- None yet.
