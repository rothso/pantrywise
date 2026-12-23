# Plan 001-03 — Plan links + list ordering; retire the heuristic

Feature: [001 — List ↔ recipe planning](../features/001-list-recipe-planning.md)
Status: Ready (depends on 001-02)

## Goal

Explicit "list plans recipe" links and ordered lists become the single source of
truth for item→recipe linkage.

## Steps

1. Migration: `pantry.list_recipes (list_id, recipe_id,
   created_at)` with PK on `(list_id, recipe_id)`;
   `created_at` orders FIFO ties within a list. One plan per recipe per list in
   v1 — same-list duplicates aren't supported. `grocery_lists.position INTEGER
   NOT NULL DEFAULT 0` backfilled from `created_at` order.
2. Proto: plan/unplan RPCs (add/remove recipe on list), list reorder support;
   `GroceryList` gains position. `buf generate`.
3. API: queries + repo/service for plan links and ordering;
   **remove the 7-day `food_id` join from the `GetGroceryLists` query in the
   same change** — related recipes now come only from plan
   links. `sqlc generate`.
4. Frontend: render planned recipes per item from the new source (message shape
   can stay); minimal reorder control for lists.

## Constraints

- Heuristic removal and plan-link introduction must ship in one change set:
  never two sources of truth for related recipes, even temporarily.
- `planned_date` is ignored everywhere in v1.

## Verify

`go build ./... && go vet ./...`; `pnpm check`. Manual:
plan a recipe to a list → it appears under its ingredients' items;
unplan → gone; reorder lists persists.
