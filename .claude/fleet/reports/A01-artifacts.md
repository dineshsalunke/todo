# Report A01 — artifacts
Status: done

## What changed
- `docs/artifacts/backlog.html` — single-file offline "Line Diagram" (4965c9d). 35 stations on four milestone lines, in backlog order. Selected slice draws dependency arcs; critical path S01, S03, S06, S07, S15, S20 is a dashed ink chain (toggle in top bar, on by default). Side panel: code, title, milestone, lane, stories (US-xx with the "As a…" line from stories.md), depends on, unblocks, five-stage pipeline (all "Not started"). Table view: sortable columns, shared filters and search. Filters: milestone, lane (Skeleton, Auth, Todos, Finding, Reminders, Ops/obs, Collaboration, Media, Recurring), free-text search over code, title, lane, milestone and story text. Legend, empty state with "Clear filters". Deep links: `#S06` (diagram), `#table/S06` (table). Keyboard: Tab into map, arrows move, Enter selects, Esc clears, `/` focuses search. Mobile (≤900px): table is the default view, panel is a bottom sheet.
- `DESIGN.md`, `.impeccable/design.json` (documenter pass), surface brief `.impeccable/surfaces/docs-artifacts-backlog-html.md`, `PRODUCT.md` (4965c9d).
- Screenshots in `.impeccable/review/` (not committed): `desktop.png` (1440x900), `mobile.png` (390, via iframe), `mobile-selected.png`, `mobile-table.png`, `desktop-table.png`, `desktop-empty.png`.

## How it was verified
- `impeccable detect --json docs/artifacts/backlog.html` → `[]`, exit 0 (an earlier "cramped-padding" warning on the view switch was fixed by restyling it).
- Headless Chrome smoke test (scratch copy, not committed), 1440x900: 16/16 checks pass: 35 stations, click selects and sets hash, 5 pipeline stages, spike dependency shown, arrow-key focus, search "webhook" → S17 only, empty state, clear, lane Auth → S04/S05/S19, M3 → 6, table 35 rows, sort, `#S34` deep link, S34 shows "All of M2".
- `grep` for http(s)/@import/url( finds no network references (only the SVG namespace string and data-URI select caret).
- Headless Chrome clamps window width, so mobile shots are an iframe at 390px.

## Deviations from the brief and why
- No subagents: finish review and documenter were run in-thread from `reference/degraded/*.md` (disclosed).
- DESIGN.md qualitative question round (north star, colour names) was not asked, since workers may not ask the user. North star taken from the locked direction, "The Line Diagram".
- Font: Helvetica Neue system stack (no font inlined); craft-floor flags system display faces, but the brief allowed system stacks and signage Helvetica is the world's voice.
- Lane assignment is mine where the sources are silent: Skeleton = S01, S02, S03, S06 (trunk before lanes split); Ops/obs = S20, S21; M2/M3/M4 lanes are named after the milestone (Collaboration, Media, Recurring). Auth/Todos/Finding/Reminders follow backlog.md.
- Slice dependency "M1"/"M2" is shown as "All of M1 (S01 to S21)" / "All of M2 (S22 to S28)"; arcs for "M1" start from the S21 interchange. The brief's critical path skips S02, so S01→S03 is drawn as one hop although S02 sits between them.
- GEN-3 (files ≤300 lines) not met: single-file deliverable is ~700 lines by brief requirement.
- Not pushed at report time; see handover.

## Conventions
General cards loaded. GEN-1 (no comments) held in JS and CSS. GEN-3 deviation above. Functions kept short; `buildStation` and `sliceHtml` are near the 40-line limit.

## Follow-ups / risks
- Finish review (degraded, in-thread) verdict: pass with minor notes. Arcs from a selected slice cross neighbouring labels (halo keeps them readable); dense selections like S06 look busy. Station labels are ~11px at 1440x900 (map fits the viewport by height).
- Stage status is static text; no progress state yet. Needs a data source once issues exist.
- No issue numbers anywhere, as required.
