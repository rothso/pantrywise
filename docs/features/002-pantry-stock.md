# 002 — Pantry stock as the source of truth

Status: Accepted
Last updated: 2026-12-22
Vision: [../vision.md](../vision.md) — pantry stock, events, projection rules
Builds on: nothing — this is the foundation feature. [001 —
List ↔ recipe planning](001-list-recipe-planning.md) consumes it.

## Summary

A persistent pantry view holds what the household actually has,
with pending amounts next to each entry showing where lists
and plans will move it.
Checking off a list item or marking a recipe completed moves quantities out of
pending and into stock immediately; users can also edit any stock level
by hand at any time.
The pantry outlives lists and is the single place to correct or add stock.

## Motivation

- The derived model had **no consumption event**:
  every cooked meal left its ingredients phantom-in-stock forever unless items
  were deleted by hand. Events fix this at the source.
- Reconstructing "what do we have" from all past lists is mental overhead;
  the pantry answers it in one place and outlives any individual list.
- One obvious correction point: adding or fixing stock for something no list
  mentions shouldn't require remembering which list it appeared on.
- Implementation win: stock lookups touch only the pantry plus _unprocessed_
  work (unchecked items, uncompleted planned recipes) —
  never compounded history.

## Behavior

- The pantry view lists foods with: **stock level**,
  **pending additions** (from unchecked list items),
  **pending subtractions** (from planned-but-not-completed recipes),
  and **projected level**. Unknown-quantity entries show in-stock / out-of-stock
  instead of a number.
- Checking off an item on any list moves its quantity into pantry stock
  immediately; un-checking reverses it (clamped at zero).
- Marking a recipe completed subtracts each ingredient's quantity from pantry
  stock, clamped at zero per ingredient. It works for any recipe —
  planned or not — and never touches list check state.
- Stock levels are manually editable at any time;
  foods that appear on no list can be added to the pantry
  directly from the same view.
- Pantry entries can opt into **unknown quantity** (spices, sauces):
  no tracked amount — assumed in stock until manually marked **out of stock**,
  at which point they stop counting toward availability. Marking them back in
  stock — or acquiring one via check-off — restores them.
- Each pantry entry keeps a **usage ledger**: which recipes have consumed it,
  when. History for observability ("what have we been cooking with this?"),
  never summed into stock.
- The pantry outlives lists: deleting a list removes only its pending
  contributions, never stock.

## Domain rules & semantics

Stock is written by exactly three event types —
everything else is read-time projection:

| Write       | Effect on stock                   | Trigger                            |
| ----------- | --------------------------------- | ---------------------------------- |
| Acquisition | + quantity (un-check: − quantity) | Check state toggles on a list item |
| Consumption | − ingredient quantities           | Recipe marked completed            |
| Manual edit | ± arbitrary                       | User edits the pantry view         |

Projections, per food+unit:

```
pending additions   = Σ qty of unchecked items for that food+unit, across all lists
pending subtractions = Σ qty of ingredients for that food+unit across planned-but-not-completed recipes
projected level      = max(0, stock + pending additions − pending subtractions)
availability        = stock + pending additions          (what feature 001's statuses use)
```

Stock is keyed per **food+unit**: quantities only combine within the same unit,
consistent with the exact-unit coverage policy.
An item whose unit matches no pantry row for its food simply
projects separately.

**Availability invariant**: acquisition moves quantity from pending additions
into stock — both are availability inputs —
so checking items off never flips a planning status by itself.
Only consumption and manual edits move availability.

**Completion clamping**: completing a recipe whose ingredients exceed stock
floors each ingredient at zero.
The shortfall is absorbed silently — accepted information loss,
correctable by manual edit.

**Unknown-quantity entries** carry no tracked amount.
Their availability is presence-based: in stock → covered for any required
quantity; marked out of stock → not covered.
Completion events never decrement them (that's exactly why the mode exists —
automatic subtraction wouldn't be accurate);
going out of stock / back in is a manual edit,
and acquisition (check-off) restores in-stock.

**Usage ledger**: every completion appends one row per ingredient use — recipe,
food+unit, when, quantity where known.
Append-only and observational only: neither stock nor
availability ever reads it.

**Seeding**: the pantry starts empty at migration;
there is no purchase history to import.

**Worked example.** Stock (entered by hand): flour 300 g.
L2 (unchecked) has a 500 g flour item; recipe _Bread_ (500 g flour,
7 g yeast) is planned on L2 but not completed.

- Flour row before any events: stock 300 g, pending additions +500 g,
  pending subtractions −500 g → projected `max(0, 300+500−500)` = 300 g;
  availability = 300+500 = 800 g.
- User checks off the flour item: stock 800 g,
  pending additions → 0. Projected stays `max(0,
800−500)` = 300 g and availability stays 800 g — the invariant holds:
  acquisition moves quantity between two inputs of the same sum,
  so it never flips a projection or a status.
- User marks Bread completed (in order, after buying): flour stock `max(0,
800−500)` = 300 g; yeast stays 0. Bread stops contributing pending
  subtractions: the row settles at stock 300 g, no pending, projected 300 g —
  availability drops to 300 g, which is exactly right:
  that flour became bread. The completion also appends ledger rows for the flour
  (and the yeast) uses.

## Edge cases

- Out-of-order completion (recipe completed before its ingredients were checked
  off) clamps at zero; no negative stock is ever stored or shown.
- A recipe stops contributing pending subtractions the moment it is completed;
  an item stops contributing pending additions the moment it is checked off.
  Unprocessed work is the only input.
- Abandoned unchecked items linger in pending additions until checked, deleted,
  or their list is deleted — deletion is the v1 lifecycle answer;
  archiving is future work.
- Un-completing a recipe is not supported in v1 (completion is one-way;
  stock can be corrected by manual edit). If it becomes annoying, revisit.
- Unit mismatch never merges quantities: a 1-cup item and a 250 g stock row for
  the same food stay separate rows and separate pending lines.
- Completing a recipe that uses an unknown-quantity ingredient records its
  ledger use but leaves the entry untouched —
  it stays available until manually marked out of stock.
- Marking an entry out of stock immediately removes it from availability (and
  therefore coverage); restoring it puts it back.

## Out of scope

- Purchase-history / receipt import (pantry starts empty).
- Unit conversion.
- List archiving (deletion is the lifecycle for now).
- Pre-suggesting list contents from pantry gaps (future work below).

## Future work

- New-list pre-suggestions: when a list plans recipes,
  offer to add ingredients the pantry lacks —
  the pantry becomes "the initial amount lists use" in the most literal sense.
  Trigger: planning feels repetitive once both features ship.
- List archiving (keeps history, drops pending contributions). Trigger:
  abandoned-list clutter in the pending columns becomes real.
- Un-completion / stock-correction flows for mistaken completions. Trigger:
  clamp surprises show up in practice.
