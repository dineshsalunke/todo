# Handover — builder3
Role: worker
Agent: todo-builder3
Fleet dir: /Users/apple/Projects/cctech/todo/.claude/fleet
Brief: /Users/apple/Projects/cctech/todo/.claude/fleet/briefs/B01-builder.md
Written: 2026-12-11, context 151k
Notes: /Users/apple/Projects/cctech/todo/.claude/fleet/notes/B01-builder3.md
Routed: findings and verification → reports/{6,13,19,25,31,37,43,49}-builder3.md; decisions (edge readiness skips Valkey, tag rules) → coordinator, who flags them to the supervisor; no memory-worthy lesson beyond the brief's no-sed-i rule.

## Goal
Gherkin stages for slices S01–S06, reporting to todo-coordinator (not the supervisor). Current assignment: PLAN ONLY for "Set up DBML format, tooling and conventions" (#8). Send the plan, wait for "go", write nothing before.

## Done (all committed, not pushed unless the coordinator says so)
- #6 Gherkin format: 87d71c0 (testing.md); tag fixes 578f322 (@US-<nn>[a-z]?), 54d9a99 (@S<nn>[a-z]?)
- #25 platform: cf8fdda · #31 sign-up: a50da5a · #37 log in + token auth: 663869d, moved to features/edge 1dcf9cb
- #43 refresh + log out: 4eec177 · #49 API keys: 8d84a71, 81cc773 · #19 create + view todo: 09f54f6, bb87d93 (@wip tags)
- #13 S01b health + request IDs: 78d12e9, ced4541, e7c6200 (edge stays ready when Valkey is down)

## State
- All feature files pass my scratch checker: /private/tmp/claude-501/s/271933272778/scratchpad/glint/glint <file> (own Go module, gherkin/go v35.1.0, never committed; may be cleared by a reboot, rebuild from the rules in testing.md "Lint rules").
- Edit the scratch source only with the Edit tool (I slipped once with sed -i).
- US-23 was updated by the supervisor in 39bad12; no further story drift known.

## In progress
Nothing half-done. Planning inputs for #8 already read:
- Issue #8: layout `docs/db/<svc>.dbml`, a template with common columns, DBML validity check in CI, rule that goose migrations follow the DBML and stay backward compatible (expand and contract, platform.md §2). Depends on OpenAPI/proto conventions. Done inside S01b (#12); close #8 when #12 closes.
- Card (~/Projects/conventions/languages/dbml.md, DBM-1..15): one file per service, Project header with database_type PostgreSQL, snake_case plural tables, id primary key, real Postgres types, explicit nullability, created_at/updated_at timestamptz default now(), enums, standalone Ref lines with delete/update actions, indexes on FKs and filter/sort columns, notes, shared shape for soft delete/outbox/idempotency tables, DBML and goose change in the same commit with CI running dbml2sql against a migrated schema.
- `dbml2sql` and `sql2dbml` are not installed on this machine. They come from the npm package @dbml/cli; plan to run via `npx --yes @dbml/cli` (no global install). The coordinator rejected an npm tool for Gherkin lint as a new project dependency (GEN-14 needs a conventions doc), so ask before proposing npx here too; fallback is a small Go check using the DBML parser if one exists, or a pg_dump-vs-dbml2sql diff in CI.
- Plan to send: (1) layout docs/db/<service>.dbml for identity, todo, notification, media (not edge, no database); (2) a template file docs/db/_template.dbml with Project header, shared columns, soft-delete, outbox, idempotency shapes; (3) validity check command; (4) DBML-vs-goose check for CI later: migrate a scratch Postgres (CNPG or a container on a port from docs/ports.md), dump the schema, compare with dbml2sql output; (5) testing.md or a new docs/plan/database.md section with the rules; ask the coordinator which file; (6) commit list and how it will be verified.

## Uncommitted
None of my lane. `git status` shows other workers' files only.

## Held files
None.

## Next steps
1. Send the coordinator the #8 DBML plan above, ask about npx vs a Go checker, wait for "go".
2. After "go": write the doc and template, verify by running the check on the template and a deliberately broken copy, report to reports/8-builder3.md, message "#8 done — <sha>".

## Open questions
- Waiting on the coordinator: npx @dbml/cli acceptable as a tool, which doc holds the rules.
- Pending user confirmation (via coordinator and supervisor): edge readiness skips Valkey (13).

## Gotchas
- Gherkin scratch checker flags any 100-599 number in a step text as a status code (use "frieda-abc", not "frieda-123").
- Stories use IDs with letters (US-02a) and slices too (S01b); tags allow `[a-z]?`.
- `conv cards` on .feature files still returns only the general card; read the gherkin card in ~/Projects/conventions/languages/gherkin.md ("## Card").

## Conventions
`conv cards docs/db/x.dbml` (after builder1's dbml doc), plus the gherkin card read directly for feature files.
