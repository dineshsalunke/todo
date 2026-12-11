# Notes I01 — issues
- Supervisor cleared pilot (S01, S06) 2026-12-11. Service split confirmed: S01 = all services, S06 = todo. Trailer: Sonnet 5.5.
- Probed: sub_issues and dependencies/blocked_by endpoints exist on the repo (GET 200).
- Generator: .claude/fleet/i01/ (slices.psv extras + file.sh). Slice code/title/stories/depends come from docs/plan/backlog.md. ids.tsv records created issues.
- Pilot filed: 15 labels, S01 parent #12 (stages #13-#17), S06 parent #18 (stages #19-#23). Verified: 5 sub-issues per parent in order, each stage blocked_by previous, milestone M1 Core, labels set, bodies regenerated with real numbers.
- Re-run is safe: file.sh create skips keys in ids.tsv; file.sh refresh re-renders all bodies (use after more slices are filed so "Depends on / Blocks" show issue numbers).
