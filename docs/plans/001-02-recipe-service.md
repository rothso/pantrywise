# Plan 001-02 — Recipe service end-to-end

Feature: [001 — List ↔ recipe planning](../features/001-list-recipe-planning.md)
Status: Ready

## Goal

Recipes become a managed entity with ingredients over the wire.

## Steps

1. Proto: new `pantrywise.recipe.v1` package (recommended —
   recipe is its own domain; grocery v1 keeps list-related RPCs only). Messages:
   `Recipe` (id, name, embedded `Ingredient`s: food id + name, quantity, unit),
   `CreateRecipe`, `ListRecipes`. `buf generate` from repo root.
2. API: `internal/recipe` gets queries, repo, service,
   mapper following the grocery package pattern; register in `server.go`;
   wire repo in `cmd/api/main.go`; `sqlc generate`.
3. Remove the unimplemented `ListRecipes` RPC from `GroceryService` in the same
   change (clean cutover — no shim, no duplicate surface).

## Constraints

- Scope is Create + List; Update/Delete can be a later bite-sized plan if
  needed. Marking a recipe completed (the consumption event) is out of scope
  here — it lands with plan 002-02.
- Naming follows the vision glossary (*recipe*, *ingredient* — no synonyms).

## Verify

`go build ./... && go vet ./...`; `pnpm check`; smoke:
create a recipe with ingredients, list it.
