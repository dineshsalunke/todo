# Report I01 — issues (pilot)
Status: partial (pilot done, waiting for go-ahead)
## What changed
- 15 labels created: slice, stage:{gherkin,openapi,dbml,e2e,impl}, lane:{skeleton,auth,todos,finding,reminders,ops,collab,media,recurring}.
- S01 Walking skeleton: parent #12; stages #13 Gherkin, #14 OpenAPI, #15 DBML, #16 e2e, #17 impl.
- S06 Create and view a todo: parent #18; stages #19 Gherkin, #20 OpenAPI, #21 DBML, #22 e2e, #23 impl.
- Generator: .claude/fleet/i01/file.sh (labels | create | refresh | render), slices.psv (per-slice extras), ids.tsv (slice:stage → number, id).
## How it was verified
`gh api .../issues/{12,18}/sub_issues`: five sub-issues each, in stage order, milestone M1 Core, correct stage + lane labels. `.../dependencies/blocked_by` on stages 2–5: each blocked by the previous. Bodies read back: parent lists stages with numbers; stage bodies name parent and blocking stage.
## Deviations / judgement calls
- Title of S01 shortened to "Walking skeleton"; full backlog wording kept in the AI part ("Scope").
- Flagged stale S01 text (single service + docker compose) in S01 body.
- S06 scope note: project/tag fields (S09, S11) and reminder scheduling (S15) come later; S06 stores title, description, due date, priority.
- Lanes: skeleton S01; auth S02–S05, S19; todos S06–S11; finding S12–S14, S18; reminders S15–S17; ops S20–S21; collab S22–S28; media S29–S34; recurring S35 (S02/S03, S06, S20/S21, S34 and M2–M4 are inferred).
- Verify commands are generic ("set by issue #6/#7/#8/#9/#10 or S01") because the repo has no tooling yet.
- Slice dependencies are text in the body ("Depends on"), not GitHub dependency links; stage chain uses real links. Trailer: Sonnet 5.5.
## Conventions
Shell only; no source code written.
## Follow-ups / risks
- Full run: ~33 issues × 6 writes with 2 s sleeps per slice; add rows to slices.psv for the other 33 slices first. After filing, run `refresh` for all so Depends/Blocks carry numbers, then add the code→number table to docs/plan/backlog.md.
- Each stage body repeats the full stories (long, but self-contained).
