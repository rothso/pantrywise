# Pantrywise Docs

Product and feature documentation.
Code conventions live in [`AGENTS.md`](../AGENTS.md) and
[`api/AGENTS.md`](../api/AGENTS.md); these docs own product semantics and domain
rules only — they never duplicate implementation guidance.

## Index

| Path | What it is |
|---|---|
| [`vision.md`](vision.md) | Product vision: core domain model, pantry-stock model, events, glossary. The durable "why". |
| [`features/TEMPLATE.md`](features/TEMPLATE.md) | Skeleton for new feature specs. Copy to `features/NNN-<slug>.md`. |
| [`features/001-list-recipe-planning.md`](features/001-list-recipe-planning.md) | List ↔ recipe planning: per-item statuses, ordered lists, search biasing. (Accepted) |
| [`features/002-pantry-stock.md`](features/002-pantry-stock.md) | Pantry stock as source of truth: events, pending projection, manual edits. (Accepted) |
| [`plans/`](plans/) | Ephemeral, bite-sized implementation plans. Deleted when shipped. |

## Two layers

**Features are declarative; plans are imperative.**

- `features/*.md` describe *what* the product does and *why*:
  observable behavior, domain rules, status semantics,
  edge-case behavior. They contain no code references — no file paths,
  table or column names, migration numbers, or commands —
  because those change and the docs must not rot.
- `plans/*.md` describe *how* to implement a slice: migrations, proto changes,
  commands, ordering constraints. They are throwaway work items:
  write at pickup, delete when merged. Nobody maintains them afterward,
  so precision beats prose.

## Conventions

1. **Status header.** Every durable doc starts with `Status:
   Draft | Accepted | Shipped`.
   - `Draft` — being written; open questions may still change the model.
   - `Accepted` — decided; implementation may proceed. Open questions are
     resolved and folded into the body.
   - `Shipped` — implemented; the doc describes what the product does today.
2. **No code references in features or vision.** Behavior and domain language
   only. Plans may and should reference code; they are the only place for it.
3. **Docs describe current truth.** Unresolved issues live in an *Open
   questions* section while a doc is `Draft`; when it moves to `Accepted`,
   fold the answers into the body and delete the section. No decision
   archaeology — that's what git history is for.
4. **Naming discipline.** Glossary terms ([vision.md](vision.md)) are the
   canonical product language, and proto/DB identifiers should match them. If
   the vision says *planned*, the wire format says `planned` —
   never `scheduled`. Renaming a glossary term is breaking-change-level:
   update docs, proto, and migrations together.
5. **Feature numbering.** `features/NNN-<kebab-slug>.md`,
   NNN zero-padded and increasing. Never renumber;
   supersede an old doc with a new one instead.
6. **Plans lifecycle.** Name plans `plans/<feature>-<step>-<slug>.md` (e.g.
   `001-03-plan-links.md`). Each states goal, steps, constraints,
   verification. Delete when shipped. Never reference a plan from a feature doc
   — it won't exist; cross-plan dependencies are stated inside
   the plans themselves.
7. **Semantic line breaks.** One sentence per line within paragraphs;
   one logical unit (list item, table row,
   comment) per line. No width-driven wrapping —
   a changed sentence should produce a single-line diff.
