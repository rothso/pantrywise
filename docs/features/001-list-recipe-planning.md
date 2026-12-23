# 001 — List ↔ recipe planning

Status: Accepted
Last updated: 2026-12-22
Vision: [../vision.md](../vision.md) — statuses, allocation, confirmed decisions
Builds on: [002 — Pantry stock](002-pantry-stock.md) —
this feature consumes its stock and availability semantics.

## Summary

Grocery lists and recipes work in tandem.
Every item on a list shows the recipe(s) it feeds underneath,
each with a relation status (`READY`, `MISSING_INGREDIENTS`,
`PLANNED_FUTURE`, `SUGGESTED`).
Lists are ordered; later lists plan future meals against pantry stock
and pending additions.
Food search is biased toward ingredients that complete planned recipes.

## Motivation

- Shopping should be driven by meals: knowing _why_ an item is on the list
  prevents both forgotten ingredients and duplicate buys.
- A household heading to the store needs to see, at a glance,
  whether planned meals are complete.
- Leftover management: near-complete unplanned recipes surface as
  suggestions instead of rotting.
- Planning next week's list today must not double-buy against this week's
  plans or the pantry.
- Recurring dishes make depletion visible ahead of time:
  seeing that oats will be gone by the time a future list needs them turns "will
  it run out?" into a glanceable answer.

## Behavior

- Each item on a list displays the recipes it feeds underneath its name,
  each with a status badge: `READY`, `MISSING_INGREDIENTS`,
  `PLANNED_FUTURE`, or `SUGGESTED`.
- Badges carry counts where useful: `PLANNED_FUTURE` shows partial coverage
  (e.g., "2 of 3 ingredients").
- Planning a recipe to a list is explicit:
  a planned recipe appears under the items it uses;
  unplanning removes it. Ingredient-name overlap no longer determines what shows
  as _planned_ — it only powers suggestions.
- Lists can be manually ordered; ordering encodes now → future and decides which
  planned recipe consumes a contested ingredient first (FIFO).
- Check state persists across reloads. Checking off moves quantity into pantry
  stock (feature 002) but never flips a status by itself —
  availability counts pending additions either way.

## Domain rules & semantics

Availability for food _f_ in unit _u_ (global — all lists contribute):

```
availability(f, u) = pantry stock(f, u) + Σ qty of unchecked f-items in unit u, across all lists
```

No per-list cutoffs: list order matters only for **allocation** —
when planned recipes compete for one ingredient, consumption is **FIFO**:
earliest plan first (by list position; within a list, by when it was planned).
Each **plan link is one cooking occasion** —
a recurring dish planned on three lists consumes three times —
and statuses evaluate a hypothetical FIFO execution of all uncompleted plans
against current availability.
Actual stock moves only at completion events.

Coverage in v1 requires an exact unit match (see vision).
An ingredient whose pantry entry is an unknown-quantity entry counts as covered
until it is marked out of stock (feature 002).

Status derivation for an item's food _f_:

1. Recipes planned on the viewed list or earlier → `READY` if every ingredient
   is covered by availability after FIFO allocation, else `MISSING_INGREDIENTS`.
2. Recipes planned on a later list → `PLANNED_FUTURE`,
   shown with partial-coverage counts (e.g., "2 of 3 ingredients") —
   this is how "it will run out by the time this list needs it" becomes visible.
3. Unplanned recipes using _f_ with **at most one uncovered ingredient** →
   `SUGGESTED` ("all but one"; a single tunable rule, provisional —
   likely to loosen later).

**Worked example.** Pantry stock (entered by hand): eggs 4 pcs, flour 300 g.
Lists in order L1 (pos 1), L2 (2), L3 (3).
Recipes: _Pancakes_ (2 cups milk, 2 pcs eggs) planned on L1;
_Bread_ (500 g flour, 7 g yeast) planned on L2;
_Overnight Oats_ (300 g oats) planned on both L1 and L2 — a recurring dish;
_Frittata_ (6 pcs eggs, 200 g cheese) unplanned.
Items — L1: 2 cups milk, 8 pcs eggs (unchecked); L2: 500 g flour,
300 g oats (unchecked); L3: 200 g cheese (unchecked).
No pantry stock for oats or yeast.

- Viewing L1: Pancakes `READY` — milk availability 0+2 = 2 cups ✓,
  eggs 4+8 = 12 pcs ≥ 2 ✓. Frittata also surfaces as `SUGGESTED` under these
  items: suggestions are global, cheese arrives via L3's pending addition (eggs
  6 ≤ 12, cheese 0+200 = 200 — fully covered).
- Event: check off L1's milk → pantry stock milk = 2 cups,
  pending additions → 0. No status flips (availability invariant).
- Event: mark Pancakes completed → eggs stock 4−2 = 2;
  Pancakes stops contributing pending subtractions.
- Viewing L2: Bread `MISSING_INGREDIENTS` —
  flour availability 300+500 = 800 g ≥ 500 ✓, yeast nowhere (availability 0) ✗.
- Event: mark Bread completed while its flour is still unchecked (out of order)
  → consumption hits stock, not pending: flour stock `max(0, 300−500)` = 0 g;
  the clamp absorbs the shortfall and the unchecked 500 g stays a pending
  addition until acquired.
- Viewing L2's oats item: the L2 plan of Overnight Oats shows
  `MISSING_INGREDIENTS` with partial coverage **0 of 1** —
  FIFO put L1's earlier plan first in line for the only oats availability (0
  stock + 300 pending = 300 g) and it consumed all of it;
  by the time L2's oats are needed, there won't be enough. The pantry oats row
  shows it too: stock 0, pending subtractions −600 g (both plans uncompleted),
  projected 0. Buying more oats is what fixes it.

## Edge cases

- Same food+unit on multiple items/lists → quantities sum before evaluation.
- Ingredient unit matching no item's or pantry row's unit → not covered in v1
  (exact-unit policy; conversion is future work).
- Items with unspecified quantity contribute zero.
- Household isolation is absolute: no household ever sees another's lists,
  recipes, stock, or pantry.
- Deleting a list or unplanning a recipe removes only pending contributions —
  never pantry stock (that is feature 002's territory).
- Check state affects stock only through acquisition;
  beyond that it never gates statuses or search ranking.

## Out of scope

- Pantry stock semantics themselves (feature 002).
- Dates on lists/recipes and any calendar UI.
- Unit conversion of any kind.
- Price/store features.

## Future work

- **Per-plan-instance adjustments**: substitutions or quantity overrides scoped
  to a single planned occurrence, so a plan can consume what the pantry actually
  has (swap an ingredient just for this week's chili). Later addition by
  decision; the FIFO/per-occurrence model already anticipates it —
  each plan link is an independently adjustable cooking occasion. Trigger:
  substitution pain shows up after v1.
- **Suggestion rule loosening**: "all but one" is explicitly provisional. Keep
  it as one tunable rule so the threshold can move toward a coverage ratio.
  Trigger: suggestions prove too rare or too common in real use.
- Dates on lists/recipes + calendar UI (move plans between lists independently).
  Trigger: v1 planning feels too rigid without week-level granularity.
- Unit conversion within dimensions (g↔kg, ml↔l,
  tsp↔cups) via conversion factors. Trigger:
  exact-unit matching causes visible false "missing" results.
- A dedicated "cook this soon" view for leftovers. Trigger:
  suggestions prove useful inside the list view first.
