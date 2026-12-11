# Handover — builder1
Role: worker
Agent: todo-builder1
Fleet dir: /Users/apple/Projects/cctech/todo/.claude/fleet
Brief: /Users/apple/Projects/cctech/todo/.claude/fleet/briefs/B01-builder.md
Written: 2026-12-11, context ~128k
Notes: /Users/apple/Projects/cctech/todo/.claude/fleet/notes/B01-builder1.md
Routed: findings and sources → notes file; batch 1 report → .claude/fleet/reports/C01-conv-batch1-builder1.md; decisions came from todo-coordinator messages (below)

## Goal
Conv doc batches for todo-coordinator, written in ~/Projects/conventions (my claim: languages/, packages/, bin/conv). Commit only my own files by explicit path with `git -c user.name=… -c user.email=…` copied from `git -C /Users/apple/Projects/cctech/todo config user.name|user.email`. No push. Edit with Edit/Write only, never sed -i (I slipped once; coordinator noted it).

## Done
- Batch 1: gherkin, k3d, kubernetes, kustomize (678c79f); helm-values + bin/conv detection for .feature, kustomization, k8s yaml, deploy/values, Tiltfile, .dbml, .proto, GHA, k6 (cdbd947). Before/after identical on thob/backend and personal/katta. Coordinator verified. Report committed (82115ff).
- Batch 2: tilt (5c56dd5); cloudnativepg + cert-manager + bin/conv apiVersion detection (c10cd59). Messaged coordinator "batch 2 done".

## State
- Coordinator's order for batch 3: (1) OpenAPI 3 spec-authoring doc (YAML style, components, problem/error shape, paging, security schemes; oapi-codegen card covers only codegen), plus detection for api/openapi.yaml if needed; (2) buf + protobuf + grpc-go; (3) DBML; (4) go-kit.
- Later (not assigned): riverpgxv5, OpenTelemetry, go-redis v9, aws-sdk-go-v2 S3, golang-jwt + x/crypto argon2id, k6, GitHub Actions, Valkey/SeaweedFS chart values, kubeconform/kube-linter. goose and pgx/v5 docs already exist.
- Don't touch the @hey-api front matter (not ours). INDEX.md, families.txt and other projects' edits stay uncommitted; `conv index` errors on that file.
- Existing package docs: packages/go/github.com/getkin, oapi-codegen, jackc, pressly, riverqueue, spf13, sqlc-dev etc.
- Doc format: front matter (name, id, kind, covers, updated, sources), `## Card` (≤25 rules, ≤450 words, `- **ID-n**`), `## Details` with `### ID-n` bad/good, Setup, Enforcement. Verify with `conv lint <file>`. Languages in languages/<name>.md; Go packages in packages/go/<module path>.md.
- Research clones live in the scratchpad `r/` dir (tilt.build, tilt-extensions, cloudnative-pg, plugin-barman-cloud, website); may be cleared.
- New detection idea for OpenAPI: add to source_files and file_languages in bin/conv (api/openapi.y*ml → openapi) and a test on a synthetic tree.

## In progress
Nothing half-edited; OpenAPI research not started.

## Uncommitted
None of mine.

## Held files (claims)
~/Projects/conventions (languages/, packages/, bin/conv).

## Next steps
1. OpenAPI 3 doc (languages/openapi.md, id OAS); detection; lint; commit; note.
2. buf + protobuf + grpc-go docs; 3. DBML; 4. go-kit (each: research, write, lint, commit, append notes).
3. Message todo-coordinator after each batch item with paths and unverified items.
4. Rewrite this handover at the next seam (context soft limit 150k).

## Open questions
None.

## Gotchas
- `kubectl --dry-run=client` fails (dead DigitalOcean context); use `kubectl kustomize`.
- Relative `find` paths have no leading slash: path globs in bin/conv need `*deploy/*` form.

## Conventions
`conv cards /Users/apple/Projects/conventions/bin/conv` (bash).
