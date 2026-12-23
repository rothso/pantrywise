# Plan 001-04 — Relation statuses

Feature: [001 — List ↔ recipe planning](../features/001-list-recipe-planning.md)
Status: Ready — feature open questions resolved 2026-12 (FIFO allocation,
per-plan-link consumption, "all but one" suggestions,
partial coverage). Dependencies: plans 001-02 + 001-03 (planned recipes to
evaluate) and 002-01 (stock for availability). Pending subtractions (002-02) are
display-only for statuses — not required here.

## Goal

Items show per-recipe status badges computed server-side.

## Steps

1. Proto: `RecipeRelationStatus` enum (`READY`, `MISSING_INGREDIENTS`,
   `PLANNED_FUTURE`, `SUGGESTED`) + status field and partial-coverage counts
   (covered/total ingredients) on `GroceryListRelatedRecipe`. `buf generate`.
2. API: compute global availability per the feature doc (pantry stock +
   unchecked pending additions, keyed food+unit;
   unknown-quantity entries in stock count as present for any required amount).
   Allocation queue: FIFO across all uncompleted plan links ordered by (list
   position, plan `created_at`), each plan link consuming independently.
   `SUGGESTED` rule = at most one uncovered ingredient —
   a single tunable constant/function (provisional per feature doc). Suggested
   recipes come from food-overlap matching —
   the only place overlap matching legitimately remains. Compute
   partial-coverage counts for every related recipe. Attach statuses
   during repo assembly.
3. Frontend: render status badges + "2 of 3"-style counts (PLANNED_FUTURE and
   anywhere counts are available).

## Constraints

- All status math stays backend-side; frontend renders, never computes.
- Availability is global — no per-list cutoffs;
  list order enters only through FIFO allocation precedence.
- Acquisition must remain availability-neutral:
  statuses must not flip when items are checked off (002 invariant).
- FIFO ties broken by plan `created_at` for deterministic ordering.

## Verify

`go build ./... && go vet ./...`; `pnpm check`. Manual:
reproduce the feature 001 worked example — Pancakes READY on L1;
Bread MISSING_INGREDIENTS on L2; Frittata SUGGESTED globally (cheese pending via
L3); the Overnight Oats FIFO case: viewing L2,
its oats plan shows MISSING_INGREDIENTS "0 of 1" because L1's earlier plan
consumed the only oats availability; no status flips from checking off milk.
