# pkd Development Guidelines

Auto-generated from all feature plans. Last updated: 2026-05-18

## Active Technologies
- Go 1.25 (backend, CGO disabled), JavaScript/Svelte 5 (frontend) + chi (router), modernc.org/sqlite (database driver), bluemonday (HTML sanitizer), TipTap v3 (rich text editor), D3.js (graph visualization), Svelte 5 + Vite (frontend build) (003-pkm-refactor)
- SQLite (single file, FTS5 for full-text search, new `document_links` table for bidirectional links) (003-pkm-refactor)
- Go 1.25 (backend, CGO disabled), JavaScript/Svelte 5 (frontend) + chi v5 (router), modernc.org/sqlite v1.48.2, Svelte 5 + Vite (004-document-date-association)
- SQLite — single file, ISO-8601 strings for timestamps, integer columns for partial dates (004-document-date-association)
- Go 1.25 (backend, CGO disabled), JavaScript/Svelte 5 (frontend) + chi v5 (router), modernc.org/sqlite v1.48.2, TipTap v3 (editor), Svelte 5 + Vite (005-document-archiving)
- Go 1.25, aws-sdk-go-v2 service/s3 v1.101.0, **aws-sdk-go-v2 feature/s3/manager (novo)**, archive/zip stdlib (ZIP64), crypto/sha256 stdlib, github.com/google/uuid v1.6.0 (005-s3-attachments-backup)
- SQLite — novo índice `idx_attachments_content_sha256`; prefixo S3 reservado `_backup-tmp/` (005-s3-attachments-backup)

- Go 1.23 (pure Go, CGO disabled) (001-personal-knowledge-db)

## Project Structure

```text
backend/
frontend/
tests/
```

## Commands

# Add commands for Go 1.23 (pure Go, CGO disabled)

## Code Style

Go 1.23 (pure Go, CGO disabled): Follow standard conventions

## Recent Changes
- 005-s3-attachments-backup: Added aws-sdk-go-v2 feature/s3/manager para streaming multipart; novo pacote `internal/backup/` (manifest/writer/reader/sweep); novo `internal/server/jobs.go` (in-memory job tracking); prefixo S3 `_backup-tmp/` reservado para artefatos transitórios; índice `idx_attachments_content_sha256`
- 005-document-archiving: Added Go 1.25 (backend, CGO disabled), JavaScript/Svelte 5 (frontend) + chi v5 (router), modernc.org/sqlite v1.48.2, TipTap v2 (editor), Svelte 5 + Vite
- 004-document-date-association: Added Go 1.25 (backend, CGO disabled), JavaScript/Svelte 5 (frontend) + chi v5 (router), modernc.org/sqlite v1.48.2, Svelte 5 + Vite
- 003-pkm-refactor: Added Go 1.25 (backend, CGO disabled), JavaScript/Svelte 5 (frontend) + chi (router), modernc.org/sqlite (database driver), bluemonday (HTML sanitizer), TipTap v2 (rich text editor), D3.js (graph visualization), Svelte 5 + Vite (frontend build)


<!-- MANUAL ADDITIONS START -->

## Branch Strategy

`main` is the only long-lived branch. Feature branches are allowed as **ephemeral** (hours/days max, merged via PR, then deleted). Never create long-lived environment branches — dev vs. prod separation is done via Docker tags, not code.

## Docker Tags

| Tag | Meaning | Target |
|---|---|---|
| `:edge` | Latest `main` commit | UNRAID (dev) — auto-updates |
| `:sha-abc1234` | Immutable, tied to a specific commit | Audit reference |
| `:stable` | Current production version | EC2 (prod) — manual promote |
| `:v1.2.3` | Immutable semver release | Production history |

To promote dev → prod: `git tag -a vX.Y.Z -m "..."` + `git push origin vX.Y.Z`. The `promote-to-prod.yml` workflow re-tags the image automatically (no rebuild).

<!-- MANUAL ADDITIONS END -->

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

When to use it:
- Use the graph for broad questions ("how does X work", "what depends on Y", "where is Z used across layers"). It links model → store → handler → Svelte UI → docs, which grep cannot.
- Skip it when you already know the file or symbol to change: read/grep directly.

Which command (cheapest first):
- `graphify def NAME` / `callers NAME` / `callees NAME` / `chain FROM TO`: terse file:line lookups.
- `graphify explain "X"` (one concept + neighbors), `graphify path "A" "B"` (how two things connect), `graphify affected "X"` (impact of a change).
- `graphify query "<question>"`: BFS, widest and noisiest. Defaults in `.graphifyrc` (budget 3000, depth 2). Use `--seed <node>` to start from a known node instead of keyword matches.
- `graphify-out/GRAPH_REPORT.md`: only for broad architecture review. Community names are auto-generated and may be imprecise.

Keeping it current:
- Git hooks (`graphify hook install`, per clone, lives in `.git/hooks/`) run the AST-only update on commit, checkout, merge and rewrite. For uncommitted code changes, run `graphify update .` (AST-only, free).
- Semantic (docs) re-extraction is rare and uses Gemini: `graphify extract . --token-budget 15000`. Keep the same backend between runs: switching models trips the shrink guard. Pass `--allow-partial` only after reviewing which nodes would be dropped.
- Required tool install: `uv tool install --force "graphifyy[sql,gemini]"` (`--force` drops any extra not listed).
- Scope is set by `.graphifyignore` (agent tooling and temp files are excluded). `graphify-out/` is not versioned.

Hooks:
- `.claude/hooks/graphify-hint.py` gives one hint per session on broad searches only. Do not run `graphify claude install`: it would overwrite this section and replace the hint hook with the noisier per-read hooks.

## Agent skills

### Issue tracker

Issues live as GitHub issues, managed via the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context layout (`CONTEXT.md` + `docs/adr/` at the repo root). See `docs/agents/domain.md`.
