# AGENTS.md - Pantrywise Backend Guide

## Project Overview

**Pantrywise** is a Go backend for managing household grocery inventories and recipes. It's a multi-tenant system
where Users belong to Households, and each Household has Grocery Lists containing Items linked to Foods, plus Recipes
with Ingredients. The SvelteKit frontend (../frontend) consumes it over ConnectRPC.

### Core Architecture

- **Module**: `pantrywise` (Go 1.26), single module in `api/`
- **Transport**: ConnectRPC v2 (`connectrpc.com/connect/v2`) mounted on stdlib `http.ServeMux` — no external
  routing framework, no REST/JSON handlers
- **Database**: PostgreSQL via `pgxpool`, accessed through sqlc-generated query code (`internal/db`)
- **Structure**: Domain-driven `internal/` packages; proto definitions live in the repo root (`../proto`)

## Design Patterns

### 1. Dependency Injection Pattern

The server wires dependencies at startup (`cmd/api/main.go`):

```go
queries := db.New(pool)

srv := pantry.NewServer(
    &grocery.Repo{Queries: queries},
    &food.Repo{Queries: queries},
)
```

CORS is applied in `main.go` by wrapping the server with `rs/cors`, using
`connectrpc.com/cors` for methods/headers/exposed-headers so the Connect protocol works from browsers.

### 2. Connect Services (not HTTP handlers)

Every domain exposes a Connect service. Service structs embed the generated
`Unimplemented*ServiceHandler` (so undeclared RPCs return `CodeUnimplemented`) and capture their repo:

```go
type Service struct {
    groceryv1connect.UnimplementedGroceryServiceHandler
    repo *Repo
}

func NewService(repo *Repo) *Service {
    return &Service{repo: repo}
}
```

All new RPCs must follow this pattern — dependencies via constructor, no globals. Services are registered
wholesale in `internal/server/server.go`:

```go
connectServer := connect.NewServer()
groceryv1connect.RegisterGroceryServiceHandler(connectServer, grocery.NewService(s.groceryRepo))
foodv1connect.RegisterFoodServiceHandler(connectServer, food.NewService(s.foodRepo))
connecthttp.Mount(protected, connectServer)
```

Adding a method to an existing service requires **no routing changes** — only proto + implementation.

### 3. Error Handling

Return typed Connect errors, never raw errors:

```go
return nil, connect.NewError(connect.CodeUnauthenticated, "household ID not found in context")
return nil, connect.NewError(connect.CodeInternal, "failed to retrieve grocery lists")
```

### 4. Middleware & Context

All routes pass through `middleware.Authenticate` (`/` is wrapped in the protected mux). It is still a **stub**:
it injects hardcoded placeholder UUIDs (zero user ID, one test household ID) into the request context. JWT
extraction is TODO — see `internal/middleware/auth.go`.

Services read tenant/user IDs from context via typed keys:

```go
householdID, ok := middleware.HouseholdID(ctx)
userID, ok := middleware.UserID(ctx)
```

### 5. Repository Pattern with sqlc

Each domain module has a `Repo` struct holding `*db.Queries` (sqlc-generated):

```go
type Repo struct {
    Queries *db.Queries
}
```

- SQL lives in annotated query files: `internal/grocery/queries/grocery.sql`, `internal/food/queries/food.sql`
- `sqlc generate` (config: `api/sqlc.yaml`) regenerates `internal/db` (package `db`, pgx/v5 driver,
  UUID columns mapped to `github.com/google/uuid`)
- Repos convert sqlc rows into domain models; joined/flat result sets are assembled in Go (see
  `grocery_repo.go`, which builds `List` → `Item` → `RelatedRecipe` trees from one flat query)
- Multi-tenancy: **every query must be scoped by `household_id`**
- Transactions: `queries.WithTx(tx)`

### 6. Configuration & Environment

Config loaded via `internal/config.Load()` at startup; `godotenv` loads `.env` from the working directory
(run from `api/`).

| Env var                | Required | Default                                                         |
| ---------------------- | -------- | --------------------------------------------------------------- |
| `DATABASE_URL`         | yes      | —                                                               |
| `ADDR`                 | no       | `localhost:8080`                                                |
| `CORS_ALLOWED_ORIGINS` | no       | local dev ports: `5173`, `4173`, `8787` (localhost + 127.0.0.1) |

Comma-separated origins; surrounding whitespace is trimmed.

### 7. Domain Models

- `internal/food.go` (package `pantry`, shared): `Food`, and `Unit` enum constants:
  `g`, `ml`, `lbs`, `cups`, `pcs`, `tsp`
- `internal/grocery`: `List` (contains `[]Item`), `Item` (references `*Food`, `[]RelatedRecipe`), `RelatedRecipe`
- `internal/recipe` (package `recipe`): `Recipe` and `Ingredient` — **model only**; no repo/service yet
- All entities use `uuid.UUID`; pointers for optional relationships, slices for 1-to-many

### 8. Proto & Code Generation

Services are defined in `../proto/pantrywise/grocery/v1/` (`grocery.proto`, `food.proto`), package
`pantrywise.grocery.v1`. Codegen is driven by `buf` from the repo root (`buf.gen.yaml`, `buf.yaml`):

- Go → `api/internal/gen` (messages + `groceryv1connect` service stubs)
- TypeScript → `frontend/src/lib/gen`

Run `buf generate` from the repo root after changing any `.proto`. **Never edit `internal/gen` or
`frontend/src/lib/gen` by hand.** Current RPC surface:

| Service        | RPC               | Status        |
| -------------- | ----------------- | ------------- |
| GroceryService | GetHousehold      | Unimplemented |
| GroceryService | ListGroceryLists  | Implemented   |
| GroceryService | GetGroceryList    | Unimplemented |
| GroceryService | CreateGroceryList | Unimplemented |
| GroceryService | AddGroceryItem    | Unimplemented |
| GroceryService | ListRecipes       | Unimplemented |
| FoodService    | SearchFoods       | Implemented   |

## Environment Setup & Database Migrations

Create `.env` in `api/`:

```
DATABASE_URL=postgres://user:password@localhost:5432/pantrywise
ADDR=localhost:8080
CORS_ALLOWED_ORIGINS=http://localhost:5173
GOOSE_DRIVER=postgres
GOOSE_DBSTRING=postgres://user:password@localhost:5432/pantrywise
GOOSE_MIGRATION_DIR=./migrations
GOOSE_TABLE=pantry.goose_db_version
```

**Migrations with Goose**: run from `api/` before starting the server — goose reads its `GOOSE_*` config from
`.env`. See `migrations/README.md` for commands, file conventions, and schema guidelines.

Run API: `go run ./cmd/api/main.go`

## Key Files to Know

| File                                                    | Purpose                                         |
| ------------------------------------------------------- | ----------------------------------------------- |
| `cmd/api/main.go`                                       | Entry point: pool, DI wiring, CORS, listen      |
| `internal/server/server.go`                             | Mux + Connect service registration + auth wrap  |
| `internal/config/config.go`                             | Env config loading                              |
| `internal/middleware/{auth,context}.go`                 | Auth stub (JWT TODO) + typed context keys       |
| `internal/grocery/{grocery,_service,_repo,_mapper}.go`  | Grocery domain: model, RPC, data, proto mapping |
| `internal/food/{food_repo,food_service,food_mapper}.go` | Food domain                                     |
| `internal/{grocery,food}/queries/*.sql`                 | sqlc query sources                              |
| `internal/db/`                                          | sqlc-generated query code (DO NOT EDIT)         |
| `internal/food.go`                                      | Shared `Food` entity + `Unit` constants         |
| `internal/gen/`                                         | buf-generated Go (DO NOT EDIT)                  |
| `migrations/`                                           | Goose SQL migrations                            |

## Common Tasks

### Adding a New RPC to an Existing Service

1. Add the message/rpc to the relevant `.proto` in `../proto/pantrywise/grocery/v1/`
2. Run `buf generate` from the repo root
3. Implement the method on the domain `Service` (`func (s *Service) Method(ctx context.Context, req *groceryv1.XRequest) (*groceryv1.XResponse, error)`)
4. Add SQL to the domain's `queries/*.sql` and run `sqlc generate` in `api/`
5. No routing changes needed

### Adding a New Service

1. Define it in a new/existing `.proto`, `buf generate`
2. Create `internal/<domain>/` with `Repo`, `Service`, model, and mapper following the grocery/food packages
3. Register it in `server.routes()`: `<domain>v1connect.Register<Service>Handler(connectServer, <domain>.NewService(s.<domain>Repo))`
4. Wire the repo in `cmd/api/main.go` and `server.NewServer`

### Adding Database Interaction

1. Add an annotated query (`-- name: QueryName :many|:one|:exec`) to `internal/<domain>/queries/`
2. Run `sqlc generate` in `api/`
3. Call it from a repo method; keep `context.Context` first and pass `householdID` for tenant scoping
4. sqlc returns typed rows/params in `internal/db`; NULL columns become `pgtype.*` types (`pgtype.Text`,
   `pgtype.Timestamp`, `pgtype.Numeric`, nullable UUIDs as pointers)

## Known Limitations & TODOs

- JWT authentication not implemented — `middleware/auth.go` injects hardcoded placeholder UUIDs for every request
- 5 of 6 GroceryService RPCs are still `Unimplemented`; `internal/recipe` has models but no repo/service
- No Go tests exist yet
- Dead code in `middleware/auth.go` (`var err error; if err != nil`) left from the stub
