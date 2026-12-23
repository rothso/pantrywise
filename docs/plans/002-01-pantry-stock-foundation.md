# Plan 002-01 — Pantry stock foundation

Feature: [002 — Pantry stock](../features/002-pantry-stock.md)
Status: Ready (after 001-01, which persists the check state
acquisition keys off)

## Goal

Pantry stock exists as materialized per-food+unit levels with a view,
manual edits, pending-additions projection, and acquisition wiring on check-off.

## Steps

1. Migration: `pantry.pantry_stock (household_id, food_id, unit,
   quantity NUMERIC NULL, out_of_stock BOOLEAN NOT NULL DEFAULT FALSE,
   updated_at, PRIMARY KEY (household_id, food_id, unit))` —
   NULL quantity = unknown-quantity entry (in stock unless out_of_stock). Also
   create the append-only `pantry.usage_ledger (ledger_id, household_id,
   recipe_id, food_id, unit, quantity NUMERIC NULL, created_at)` —
   written by completions (plan 002-02), never read for stock math. No seed rows
   — the pantry starts empty by decision.
2. Proto: new `pantrywise.pantry.v1` package —
   `ListPantry` (returns stock rows + computed pending additions/projected
   levels), `UpdatePantryStock` (manual edit / create row;
   negative quantities clamped or rejected —
   pick one and match feature 002's clamp rule;
   also toggles unknown-quantity entries out-of-stock / back
   in). `buf generate`.
3. API: `internal/pantry` queries/repo/service/mapper per the grocery pattern;
   pending-additions projection = join over unchecked grocery items grouped by
   food+unit. Register in `server.go`, wire in `main.go`; `sqlc generate`.
4. Acquisition wiring: on check (and reverse on un-check),
   adjust the pantry_stock row for that item's food+unit — symmetric,
   clamped at zero (feature 002 rule). This extends the SetItemPurchased
   handler from 001-01.
5. Frontend: pantry view page — stock / pending additions / projected columns;
   known-quantity rows get inline quantity edit,
   unknown-quantity rows show "unknown" with an in-stock / out-of-stock toggle;
   add-food-not-on-any-list flow (choose mode at creation).

## Constraints

- Quantities only combine within food+unit; never merge across units.
- Acquisition must not change availability (pending → stock is neutral) —
  statuses don't exist yet, but keep the invariant in the projection math.
- Manual edits clamp at zero like every other stock write.
- Unknown-quantity entries contribute presence, not quantity, to availability:
  in stock → they cover any required amount;
  out of stock → they don't. Acquisition restores them in-stock.

## Verify

`go build ./... && go vet ./...`; `pnpm check`. Manual: edit a stock level;
check off a matching list item → stock rises, pending drops,
projected unchanged; un-check → reverses to floor at zero;
toggle a spice entry out of stock → it stops counting toward availability,
toggle back → returns.
