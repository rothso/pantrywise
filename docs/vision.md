# Product Vision

Status: Accepted
Last updated: 2026-12-22

Pantrywise connects *what you buy* to *what you cook*:
a persistent pantry holds what you have,
grocery lists and recipe plans are pending work against it,
and shopping suggestions are biased toward completing meals.
A household shops with dinner in mind, not just a pile of foods.

## Core domain model

| Entity | Role |
|---|---|
| Household | Tenant boundary; owns everything below |
| Food | Household-specific grocery item kind (Milk, Eggs, …) |
| Pantry stock | Materialized on-hand quantity per food+unit; the source of truth for what you have |
| Grocery List | Ordered collection of items; v1 has no dates |
| Grocery Item | A food + quantity on a list; unchecked = pending addition, checked off = acquired into pantry stock |
| Recipe | Household meal with named ingredients (food + quantity + unit); can be marked completed |
| Plan link | Explicit "list L plans recipe R" association — one cooking occasion |

Lists are **ordered** (manual position, not creation time).
Order encodes time: earlier lists are "now", later lists are "future".
Dates on lists/recipes are anticipated for a future calendar UI but are
deliberately out of scope for v1 — any existing planned-date field
is kept but ignored.

## Pantry stock is the source of truth

The central rule of the product:

> **The pantry holds what you have.**
> List items and recipe plans are pending work against it —
> they change *projected* stock, never actual stock,
> until acquisition (checking off), consumption (completing a recipe),
> or a manual edit moves a quantity.

Three rules derive from this:

1. **Stock is materialized and event-driven.** Pantry stock is written by
   exactly three things:
   - **Acquisition** — checking off a list item moves its quantity into pantry
     stock (un-checking reverses it, clamped at zero).
   - **Consumption** — marking a recipe completed subtracts its ingredient
     quantities from pantry stock (clamped at zero per ingredient),
     independent of any list's check state.
   - **Manual edit** — the user changes a stock level directly,
     at any time. This is also how foods that appear on no
     list enter the pantry.
2. **Pending is a projection, never storage.** Pending additions = unchecked
   list items across all lists; pending subtractions = ingredients of
   planned-but-not-completed recipes. Projected level = `max(0,
   stock + additions − subtractions)`. Because events move quantities at
   check-off and completion time, history drops out of computation —
   nothing compounds over past lists.
3. **Planning-time availability = stock + pending additions.** Statuses count
   what is coming in. A useful invariant: acquisition alone never flips a status
   (quantity moving pending → stock is availability-neutral);
   only consumption or manual edits move availability.

**Coverage**: a recipe ingredient is *covered* when availability meets
its required quantity.
In v1 coverage requires an **exact unit match** —
"1 cup" does not cover "250 g".
Quantities only combine within a unit, so pantry stock is keyed per food+unit.
Unit conversion within a dimension (g↔kg, ml↔l) is documented future work;
cross-dimension equivalence (a cup of flour vs grams of flour) is
out of scope entirely.

**Allocation**: when several planned recipes compete for the same ingredient,
consumption is **FIFO** — earliest plan first (by list position; within a list,
by when it was planned).
Each **plan link is one cooking occasion**:
a recurring dish planned on three lists consumes three times.
A recipe's status reflects what is left after earlier plans in the FIFO queue;
statuses evaluate a hypothetical FIFO execution of all uncompleted plans against
current availability — actual stock moves only at completion events.

**Unknown-quantity entries**: not everything is weighable.
Pantry entries can opt out of quantity tracking (spices, sauces):
assumed in stock until manually marked **out of stock**,
consumption never auto-decrements them, and coverage treats them as
satisfied while in stock.

**Usage ledger**: every consumption event also appends a history record —
which recipe used which ingredient, when.
The ledger is observational only: it never sums into stock or availability;
it exists to answer "what have we been cooking with this?".

## List ↔ recipe planning

- Plans are **explicit**: a plan link says "list L plans recipe R". There is no
  inference from food overlap for planned recipes.
- Food-overlap matching survives for exactly one purpose:
  powering **suggested recipes**.
- A list's items display the recipes they feed underneath,
  each with a relation status.
- Multiple lists may exist at once; later plans are evaluated against pantry
  stock and pending additions. Each plan link is one cooking occasion —
  a recurring dish planned on several lists consumes once per occurrence —
  and FIFO plan order decides who gets contested ingredients first.

### Recipe relation statuses

Statuses describe how a recipe relates to the item being viewed:

| Status | Meaning |
|---|---|
| `READY` | Planned on this (or an earlier) list and every ingredient is covered by availability — pantry stock plus pending additions. |
| `MISSING_INGREDIENTS` | Planned, but at least one ingredient is not covered. |
| `PLANNED_FUTURE` | Planned on a *later* list. Shown with partial coverage ("2 of 3 ingredients") so running out before the list's turn is visible. |
| `SUGGESTED` | Not planned anywhere, but uses this ingredient and covers it well enough to be realistic — leftover management ("you have everything but one egg for the stir-fry"). |

Statuses are computed server-side and delivered with each related recipe.
Clients render them; they never compute coverage themselves.

### Search biasing

Food search stays a single mechanism, but its ranking is biased toward
ingredients that *complete* recipes: foods needed by `MISSING_INGREDIENTS`
recipes rank higher, and foods that would turn a nearly-complete recipe into
`READY` rank above those.
A sort tweak, not a new endpoint or filter.

## Confirmed decisions (2026-12)

| # | Decision | Choice |
|---|---|---|
| 1 | Recipe ↔ list attachment | **Explicit plan links**; food matching only powers suggestions |
| 2 | Stock source of truth | **Materialized pantry stock**; manually editable; outlives lists |
| 3 | Acquisition event | Checking off moves quantity pending → pantry stock; un-checking reverses (clamped) |
| 4 | Consumption event | Completing a recipe subtracts ingredients from pantry stock, clamped at zero; independent of list check state |
| 5 | Planning-time availability | **Pantry stock + unchecked pending additions**, global across all lists |
| 6 | Unit policy for coverage | **Exact same-unit match** in v1; quantities combine only within a unit |
| 7 | Initial pantry | Starts **empty** at migration; users add what they have manually |
| 8 | Contested-ingredient allocation | **FIFO by plan order** — earliest list position, then plan creation; each plan link consumes independently (recurring dishes count per occurrence) |
| 9 | Suggestion threshold | **"All but one"**: an unplanned recipe with at most one uncovered ingredient. Provisional — likely to evolve; kept as one tunable rule |
| 10 | Unknown-quantity pantry entries | Opt out of quantity tracking (spices); in stock until marked out; consumption never auto-decrements |
| 11 | Usage ledger | Append-only consumption history — which recipes used an ingredient; never summed into stock or availability |

## Non-goals (v1)

- Dates on lists/recipes and any calendar UI.
- Unit conversion of any kind.
- Price/store features (removed earlier; not returning in v1).
- Purchase-history or receipt import — the pantry starts empty
  and is filled by hand.

## Glossary

Canonical names.
Proto and DB identifiers should match these (see conventions in
[README.md](README.md)).

| Term | Definition |
|---|---|
| Pantry stock | Materialized quantity of a food+unit believed on hand. Source of truth for inventory; written only by acquisition, consumption, or manual edit. Outlives lists. |
| Pending additions | Summed quantities of unchecked list items for a food+unit, across all lists. Become pantry stock on acquisition. |
| Pending subtractions | Summed ingredient quantities for a food+unit across planned-but-not-completed recipes. Become consumption on completion. |
| Projected level | `max(0, pantry stock + pending additions − pending subtractions)`. |
| Availability | Pantry stock + pending additions; what planning-time coverage is evaluated against. |
| Acquisition | Event: checking off a list item moves its quantity from pending additions into pantry stock; un-checking reverses it (clamped at zero). |
| Consumption | Event: marking a recipe completed subtracts ingredient quantities from pantry stock (clamped at zero per ingredient); independent of list check state. Also appends to the usage ledger. |
| Manual edit | Direct user change to pantry stock; also how foods on no list enter the pantry, and how unknown-quantity entries go out of stock / back in. |
| Unknown-quantity entry | Pantry row without a tracked quantity (e.g., spices). Counted as available until marked out of stock; consumption never decrements it. |
| Out of stock | Manual state on an unknown-quantity entry: not counted toward availability until restored. |
| Usage ledger | Append-only history of consumption events (which recipe used which ingredient, when). Observational only — never feeds stock or availability. |
| Coverage | Whether availability satisfies a recipe ingredient's quantity, in a matching unit. |
| Plan link | Explicit association between a grocery list and a recipe it plans to cook. Each link is one cooking occasion: recurring dishes consume once per occurrence. |
| Planned recipe | A recipe connected to a list by a plan link. |
| Suggested recipe | An unplanned recipe that uses a food on the list and leaves at most one ingredient uncovered — worth cooking. Status `SUGGESTED`. |
| Recipe relation status | The classification of how a recipe relates to a displayed item: `READY`, `MISSING_INGREDIENTS`, `PLANNED_FUTURE`, `SUGGESTED`. |
