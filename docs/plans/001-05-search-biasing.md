# Plan 001-05 — Search biasing

Feature: [001 — List ↔ recipe planning](../features/001-list-recipe-planning.md)
Status: Blocked on 001-04 (needs statuses to rank against)

## Goal

Food search ranks ingredients that complete planned recipes higher.

## Steps

1. API: extend the food-search query with a ranking signal —
   foods required by `MISSING_INGREDIENTS` recipes rank above plain matches;
   foods that would turn a nearly-complete recipe into `READY` rank highest.
   Keep it a sort tweak on the existing search RPC,
   not a new endpoint or filter.

## Constraints

- Same-mechanism rule: no parallel "completeness" endpoint; ranking only.
- Household scoping unchanged.

## Verify

`go build ./... && go vet ./...`; manual: with Bread missing yeast,
searching "yeast" ranks it above an unrelated food match.
