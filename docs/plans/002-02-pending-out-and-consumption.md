# Plan 002-02 — Pending subtractions + consumption event

Feature: [002 — Pantry stock](../features/002-pantry-stock.md)
Status: Blocked on 002-01 (stock rows to subtract from), 001-02 (recipes exist),
and 001-03 (plan links define "planned")

## Goal

Planned-but-not-completed recipes project as pending subtractions,
and marking a recipe completed consumes ingredients from pantry stock.

## Steps

1. Migration: `ALTER TABLE pantry.recipes ADD COLUMN completed_at TIMESTAMP
   NULL;` (completion is one-way in v1 — no un-complete flow).
2. Proto: `MarkRecipeCompleted` RPC on the recipe service (recipe_id only —
   completion state derives from completed_at). `buf generate`.
3. API: pending-subtractions projection = ingredient quantities of planned,
   not-completed recipes grouped by food+unit;
   add to the pantry view read model so projected level = `max(0,
   stock + additions − subtractions)`. Completion handler subtracts each
   ingredient from its pantry_stock row, clamped at zero per ingredient (feature
   002 rule), and skips unknown-quantity entries entirely (no decrement;
   presence unchanged). Every completion appends usage_ledger rows for each
   ingredient use — recipe, food+unit, when, quantity where known;
   the ledger is append-only history and never sums into stock.
4. Frontend: "Mark completed" action wherever a recipe is shown (planned-list
   item context and/or recipe detail); pending-subtractions
   column in the pantry view.

## Constraints

- Completion never touches list check state (independent-coupling decision) —
  a completed recipe's ingredients may still sit unchecked on its list;
  checking them off afterwards still acquires into stock.
- Clamp, don't block, don't go negative: out-of-order completion floors each
  ingredient at zero and absorbs the shortfall silently.
- Unknown-quantity ingredients are ledger-recorded but never decremented or
  blocked on by completion; they stay available until manually
  marked out of stock.

## Verify

`go build ./... && go vet ./...`; `pnpm check`. Manual:
reproduce feature 002's worked example —
flour row shows stock/additions/subtractions/projected;
complete Bread after acquisition → flour settles at 300 g, yeast untouched,
pending subtractions drop; then complete another recipe out of order → its
ingredients clamp at zero, never negative;
completing a recipe that uses an unknown-quantity spice appends a ledger row and
leaves the entry in stock.
