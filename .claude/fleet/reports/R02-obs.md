# Report R02 — obs
Status: done

## What changed (files, commit SHAs)
- docs/plan/observability.md (recommendation and comparison)
- .claude/fleet/notes/R02-obs.md
- This report. SHA: see supervisor message.

## How it was verified (commands + key output)
Research only; no code. Six web searches. Every figure is tagged [doc], [vendor] or [unmeasured] in the doc. Nothing was measured by us.

## Deviations from the brief and why
- Did not run an advisor-reviewed plan step: the brief did not say "worker proposes".
- Did not comment on issue #11 (no instruction to run `gh issue comment` was confirmed safe to do before supervisor review); the supervisor can add the link, or tell me to.

## Conventions
Docs only; conv cards printed general rules, none apply to markdown beyond plain, concise writing.

## Follow-ups / risks
- Numbers are unmeasured: add a small k3d measurement task (RSS/CPU for Jaeger vs VictoriaTraces under k6).
- Library paths (otelsql, redisotel, minio) unconfirmed; check in S01.
- Decision for the user: Jaeger vs VictoriaTraces for deployed env (doc, "Open choice").
- R01 events must reserve `traceparent` in the event envelope.
