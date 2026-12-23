# Plan 001-01 — Close the grocery CRUD loop

Feature: [001 — List ↔ recipe planning](../features/001-list-recipe-planning.md)
Status: Ready

## Goal

Items can actually be added to a list, and check state survives reload.

## Steps

1. Migration (goose from `api/`): `ALTER TABLE pantry.grocery_items ADD COLUMN
   purchased_at TIMESTAMP NULL;`
2. Proto (`proto/pantrywise/grocery/v1/grocery.proto`):
   - Add purchased flag/timestamp to `GroceryListItem`.
   - Add `SetItemPurchased` RPC (item_id + purchased).
   - `buf generate` from repo root.
3. API: annotated queries in `internal/grocery/queries/grocery.sql`;
   implement `AddGroceryItem` and `SetItemPurchased` on the grocery service
   (pattern per `api/AGENTS.md`); `sqlc generate`.
4. Frontend: replace the console.log action in `routes/grocery/+page.server.ts`
   with a real `addGroceryItem` call; bind the `GroceryItem.svelte` checkbox to
   `setItemPurchased` (delete the local `$state`).

## Constraints

- Purchased state persists here as bookkeeping;
  acquisition wiring (check-off → pantry stock) lands with the pantry
  foundation, plan 002-01. Nothing else may read it for
  availability or status logic.

## Verify

`go build ./... && go vet ./...` in `api/`; `pnpm check` in `frontend/`.
Manual: add an item, reload (persists), toggle check, reload (persists).
