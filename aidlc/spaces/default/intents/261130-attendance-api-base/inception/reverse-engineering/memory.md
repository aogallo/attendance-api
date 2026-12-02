<!-- INVARIANT: examples are single-line HTML comments so a fresh template parses to total=0 (MEMORY_EMPTY). Do NOT un-comment or split across lines. t100 guards this. -->
> This file is kept up to date automatically while the stage runs.

## Interpretations
<!-- example: 2026-05-29T10:14:32Z — chose REST over GraphQL; the consuming team only needs CRUD, revisit if subscriptions land -->
- 2026-11-30T22:14:20Z — Full rescan of the current `develop` working tree as scope `./`; the repo is brownfield but implemented code is limited to `internal/auth`, with the rest captured as approved/planned documentation.

## Deviations
<!-- example: 2026-05-29T10:14:32Z — skipped the optional caching layer the stage prose suggested; the dataset is small enough that it adds risk -->

## Tradeoffs
<!-- example: 2026-05-29T10:14:32Z — picked TDD over BDD this run; the team is unit-first and the domain is well-understood -->
- 2026-11-30T22:14:20Z — Developer ran alone (collaborators off) and both scanned and synthesized the nine CodeKB artifacts; the architect link was not dispatched by design.

## Open questions
<!-- example: 2026-05-29T10:14:32Z — confirm the retention window with compliance before the next stage hardens the schema -->
- 2026-11-30T22:14:20Z — The staged Scope of Analysis block arrived as `schema_version` with a nested `fingerprint`; it was corrected to the template's `scope_version` and top-level `fingerprint` before publishing, so future scans should emit the template shape directly.
