---
version: 1
slug: "docs-artifacts-backlog-html"
primary_target: "docs/artifacts/backlog.html"
related_targets: []
---

# Surface brief: backlog review artifact

Surface: docs/artifacts/backlog.html. Mode: operate. Build path: code-led. Audience: project lead and Go engineers in planning reviews, on a laptop or desktop, offline.

## Direction contract

THESIS: The backlog is a transit map, not a board. Order and dependencies read first, detail on demand. It refuses the category default of a kanban board or a flat issue list as the page structure.

OWN-WORLD: White ground, ink #1a1a1a, four milestone lines as colour (M1 green #0a7a3d, M2 amber #e0a100, M3 blue #1d4ed8, M4 magenta #c2185b). Slices are stations on 8px rounded lines with short ticks. Dependencies across lines are interchange rings. Transit-signage sans (system Helvetica stack), bold station codes, 2px ink rules, 4px radii, pill meta tags, no shadows, no gradients.

STORY: A reviewer sees all 35 slices, their build order and the critical path S01, S03, S06, S07, S15, S20 within seconds. They click or tab to a station and read its stories, dependencies, unlocks and the five-stage pipeline. They switch to the table to sort and search, and deep-link a slice by URL hash.

FIRST VIEWPORT: Top bar 60px: title left, milestone select, lane select, search, view switch. Legend strip 40px with the four lines, slice counts and the interchange key. Below: the line diagram fills the left, a 360px side panel on the right with a milestone-coloured strip, code badge, title, meta pills, stories, depends on, unlocks, stages. The selected station is an ink-filled label. Primary action: select a station.

FORM: "The Line Diagram", locked on the decision page, seed: seed:3d1b2915662e42b5. Matches .impeccable/mocks/decision/model-pick.html.

Signature move: dependency edges of the selected slice draw themselves over the map as dashed arcs.

FINISH: unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
