# AGENTS.md — Pantrywise

Pantrywise is a household grocery inventory and recipe manager. Multi-tenant: Users belong to Households; each
Household owns Grocery Lists (Items → Foods) and Recipes (→ Ingredients).

## Repository Layout

| Path        | What it is                                                        |
| ----------- | ----------------------------------------------------------------- |
| `api/`      | Go backend (ConnectRPC + sqlc/pgx + Goose migrations)             |
| `frontend/` | SvelteKit 2 / Svelte 5 app (Cloudflare adapter, Tailwind v4)      |
| `proto/`    | Shared API contracts — single source of truth for the wire format |

The frontend consumes the backend over ConnectRPC; there is no REST/JSON layer.

**Backend details live in [`api/AGENTS.md`](api/AGENTS.md)** — read it before touching anything under `api/`.
It covers service/repo/mapper patterns, sqlc workflow, migrations, config, and per-RPC status.

## Cross-Cutting Rules

### Proto & codegen

- All API contracts are defined in `proto/pantrywise/**` (currently `grocery/v1`).
- After changing any `.proto`, run **`buf generate` from the repo root**. It regenerates:
  - `api/internal/gen/` — Go messages + Connect stubs
  - `frontend/src/lib/gen/` — TypeScript messages + Connect clients
- **Never hand-edit `api/internal/gen/` or `frontend/src/lib/gen/`.**

### SQL

- SQL lives in annotated query files: `api/internal/<domain>/queries/*.sql`.
- Run `sqlc generate` from `api/` after editing them; regenerates `api/internal/db/` (do not edit).
- Every query must be scoped by `household_id` (multi-tenancy is enforced in SQL, not middleware).

### Migrations

- Goose SQL migrations in `api/migrations/`; run from `api/` with the `GOOSE_*` env vars in `api/.env`.
  Conventions: see `api/migrations/README.md`.

## Commands

| Where       | Command                          | Purpose                                          |
| ----------- | -------------------------------- | ------------------------------------------------ |
| repo root   | `buf generate`                   | Regenerate Go + TS from proto                    |
| `api/`      | `go run ./cmd/api/main.go`       | Run API (needs `.env`; default `localhost:8080`) |
| `api/`      | `go build ./... && go vet ./...` | Compile + static check                           |
| `api/`      | `sqlc generate`                  | Regenerate query code                            |
| `frontend/` | `pnpm dev` / `pnpm build`        | Dev server / production build                    |
| `frontend/` | `pnpm check`                     | `svelte-check` (types + a11y)                    |
| `frontend/` | `pnpm lint` / `pnpm format`      | Prettier + ESLint / auto-format                  |
| `frontend/` | `pnpm test`                      | Vitest (browser project needs Chromium)          |

Frontend uses pnpm (`packageManager: pnpm@12.10.1`); there is no root-level package manager.
Backend has no tests yet — verify Go changes with `go build ./...` and `go vet ./...`.

## AI Tooling in This Repo

Svelte work is routed through dedicated tooling; use it instead of editing `.svelte` files ad hoc:

- **Subagent**: `.omp/agents/svelte-file-editor.md` — invoke the `svelte-file-editor` agent for any
  task creating, editing, or reviewing a `.svelte` / `.svelte.ts` / `.svelte.js` file. It fetches docs
  and validates with `svelte-autofixer`.
- **Skills**: `.agents/skills/` — `svelte-code-writer` (CLI/docs lookup) and
  `svelte-core-bestpractices` (Svelte 5 patterns), pinned by `skills-lock.json` from
  `sveltejs/ai-tools`. Do not edit these directories by hand; update via the skill's install tooling.
- **MCP**: `.mcp.json` — official Svelte MCP server (`list-sections`, `get-documentation`,
  `svelte-autofixer`).
