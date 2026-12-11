# Notes C01 — coordinator

## Claims (current)
| paths | builder | task | since |
|---|---|---|---|
| ~/Projects/conventions own docs + bin/conv (commit by path, no push; never INDEX.md/families.txt) | builder1 | conv batch 4 | 2026-12-11 |
| .claude/fleet/notes/C01-coordinator.md, reports/C01-*.md | coordinator | C01 | 2026-12-11 |
| docs/plan/testing.md (slice tag @S<nn>[a-z]? only) | builder3 | #13 fix | 2026-12-11 |
| features/edge/, features/identity/ (S01b files from #13) | builder3 | S01b Gherkin (#13) fix | 2026-12-11 |
| (none: plan only) | builder3 | DBML setup (#8) plan | 2026-12-11 |
| go.mod, go.sum | builder2 | until S01b | 2026-12-11 |
| deploy/**, Tiltfile, scripts/cluster.sh, k3d cluster `todo` | builder2 | S01 impl (#29) | 2026-12-11 |

## Log
- 2026-12-11 start. Hello to builder1–3: all three replied (delivery works both ways). builder2 = `todo-builder2 [fc1db4]` (an offline duplicate row exists).
- Issues today: #12–17 are the old "S01 Walking skeleton" (to be retitled S01b), #18–23 S06. "S01 Local platform" not filed yet. Do not assign from old numbers; re-run `gh issue list` first.
- builder1: conv batch 1 = gherkin, k3d, k8s manifests + Kustomize, Helm values. Later batches (draft): Tilt, CNPG, DBML, buf/protobuf/grpc, go-kit, riverpgxv5, OTel, go-redis v9, aws-sdk-go-v2, golang-jwt + x/crypto, k6, GitHub Actions.
- Finding: `conv cards` detects languages only from a hardcoded extension list in bin/conv. .feature, k8s/Helm yaml, Tiltfile, .dbml, .proto, k6 js, GH Actions yml are not detected, so the gate passes silently. Asked supervisor (options: extend bin/conv / project override / manual).
- Conventions repo is dirty with other projects' edits; builder1 writes but does not commit until supervisor sets policy.
- Asked supervisor: library picks (go-redis v9, golang-jwt/v5, x/crypto hash), and board conflict "Valkey + MinIO in Docker" vs platform.md (all in k3d, SeaweedFS). Default: follow platform.md.
- Supervisor answers: libs = go-redis v9, golang-jwt/jwt v5, argon2id via x/crypto; SeaweedFS chart picked in S01. platform.md holds (all in k3d, SeaweedFS, no compose). conv detection + conventions-repo commits: with the user; until then builder1 writes, no commits, no bin/conv.
- User decided: builder1 extends bin/conv detection (check a non-todo repo before/after); builder1 commits own docs + bin/conv in conventions repo by path, no push, never INDEX.md/families.txt/other dirty files. Passed to builder1; claim extended to bin/conv.
- builder1 seam ~155k: conventions 678c79f (gherkin, k3d, kubernetes, kustomize docs; committed with user's identity from todo repo since conventions repo has none). Handover 7616992. Asked supervisor to reset it. Batch 1 left: helm-values doc, bin/conv detection, report, gap list.
- builder1 reset by supervisor. Issue numbers now: S01 Local platform #24 (stages #25 Gherkin, #26 OpenAPI, #27 DBML, #28 e2e, #29 impl), S02 #30, S03 #36, S04 #42, S05 #48, S06 #18; #12 → S01b after refresh. Bodies are placeholders: don't edit bodies until todo-issues reports done; comments OK.
- Assigned: builder2 docs/ports.md; builder3 #6 (plan first) then #25; builder1 batch 2 priority Tilt, CNPG, cert-manager (S01 needs them), batch 3 DBML, buf/proto/grpc, go-kit.
- Gate for S01 impl (#29): needs helm-values, Tilt, CNPG docs + conv detection.
- #6 plan approved (builder3): style guide + layout features/<area>/<slug>.feature, @US-nn per scenario, @S<nn> per feature; example in guide only. No npm gherkin-lint (new dep, can't enforce @US-nn); tools/gherkinlint (Go, cucumber gherkin parser) lands in S01b + CI. Today: scratch parser check only. TODO for builder1: conventions doc or families line for github.com/cucumber/gherkin/go before S01b.
- #24 ports.md fc91897 verified (block 14100–14119, all free by lsof + docker) → pushed 7c46483..bbd8ecc. builder2 next: read-only tool check report (24-tools-builder2.md); then installs need user OK.
- conv batch 1 done: conventions 678c79f + cdbd947 (helm-values, bin/conv detection). Verified in scratch repo: feature→gherkin, kustomization→kustomize, k8s yaml (by content)→kubernetes, deploy/values→helm-values; Tiltfile/.dbml/GHA → "No conventions doc yet" (gate works; detection needs files to exist). builder1 used one `sed -i` on bin/conv (rule slip, flagged). INDEX.md uncommitted (other project's bad front matter breaks `conv index`).
- Batch order: 2 = Tilt, CNPG, cert-manager; 3 = OpenAPI spec-authoring doc, buf/protobuf/grpc, DBML, go-kit; later: riverpgxv5, OTel, go-redis, aws-sdk-go-v2, jwt+argon2id, k6, GHA, cucumber/gherkin/go, Valkey/SeaweedFS values, kubeconform.
- #6 Gherkin setup done 87d71c0, reviewed (testing.md), pushed …a3387ae, issue closed (lint tool + CI → S01b #12). Slip: that push also carried builder2's tools report a3387ae before I'd read it; read afterwards, fine. Check range first, always.
- #25: platform scenarios tagged @S01 on Feature only (exempt features/platform/ from @US rule); smoke test uses probe pods standing in for edge/identity. testing.md claim re-granted to builder3 for that change.
- Tools: asked user OK for `brew install k3d helm tilt buf k6 kubectl-cnpg`; builder2 to install and own k3d. Docker VM 7.75 GiB → 1 PG instance default.
- Next: builder2 → #28 e2e after #25 lands.
- #25 cf8fdda reviewed (5 Rules, @S01, probes), pushed …8ccd3b0, closed. #26/#27 closed "not planned": infra slice.
- builder3 → "S02 Gherkin features: Sign up" (#31), claim features/identity/. S02 issues: #30 parent, #31 gherkin, #32 openapi, #33 dbml, #34 e2e, #35 impl.
- builder2 → #28 plan only; open point: godog needs go.mod (plan says S01b). Options a) minimal root go.mod in S01 (needs supervisor OK, moves go.mod ownership to builder2), b) plain Go tests, c) shell. Coordinator leans (a).
- Push rule for me: run `git log origin/main..main` before each push; only push verified commits.
- Resumed after /clear (new session, re-registered). #31 a50da5a reviewed vs US-01 (10 scenarios, all @US-01; 2 assumptions kept, told supervisor), pushed …72c2a21, closed.
- conv batch 2 verified: conventions 5c56dd5 (tilt), c10cd59 (cnpg, cert-manager, detection); `conv lint` ok. Install order cert-manager → CNPG ≥1.30 → Barman plugin → ObjectStore+Cluster; posted on #29 with fixed names.
- builder2 #28 approved (board: go.mod created in #28, builder2 owns until S01b). builder3 → #37 S03 Gherkin. Installs still unanswered → #29 blocked.
- OpenAPI doc de97353 verified (`conv lint` ok). Picks 3.1.1 on oapi-codegen README only [inferred]: #7 setup must run oapi-codegen on a 3.1 sample and pick a spec linter (Redocly/Spectral).
- #37 663869d reviewed vs US-02: approved, 4 assumptions told to supervisor. access-token-auth.feature → features/edge/ (testing.md: area = owning service; middleware in edge). Push + close #37 after the move.
- builder1 at seam 148k (handover 179d941); asked supervisor to reset. Resumes buf/proto/grpc, DBML, go-kit.
- builder3 → #43 S04 Gherkin after the move.
- #37 pushed …4eec177, closed. SLIP: that push also carried #43 (4eec177), committed between my range check and the push. Reviewed #43 afterwards vs US-02a: fine, closed. New push rule: `git push origin <verified-sha>:main`, never bare `main`.
- builder3: testing.md tag rule → @US-<nn>[a-z]? (story US-02a); then #49 S05 Gherkin, then #19 S06 Gherkin.
- /loop started. Tag fix 578f322 checked, pushed …e39987a (by SHA). builder1 (reset, back) proto/buf/grpc docs conventions 480cbca, lint ok; buf plugin ref/version [inferred]: #7 setup must run buf generate. Next DBML, go-kit.
- #49 8d84a71 reviewed vs US-03: one change — drop "Integration sees exactly what the owner sees" (lists todos = S06 dep; S05 depends only on S03). NOT pushed; push + close after the fix. Assumptions (key needs a name; keys private per User; last-used shown/updated) → tell supervisor at close.
- #19 09f54f6 reviewed vs US-05/06. Decisions: reminders @wip (S15 #103), project/tag scenarios @wip, no seeding (S09 #67, S11 #79); commented on each. @wip commit bb87d93 (7 scenarios + 2 reminders).
- #28 6f1d84e verified (vet clean; no cluster: 20/20 fail on first step, 0 undefined), closed; name contract posted on #29. builder2 reset at seam (f35f8c0).
- Pushed …bb87d93; closed #49 (8d84a71+81cc773) and #19. Supervisor told assumptions.
- builder1 batch 3 done: de97353 openapi, 480cbca buf/proto/grpc, b9cad90 dbml, f42cc87 go-kit; lint ok. Batch 4 order: Valkey+SeaweedFS values, kubeconform → cucumber/gherkin/go, GHA, go-redis v9 → jwt v5, argon2id. Later: OTel, riverpgxv5, aws-sdk S3, k6.
- #29 plan approved (ports match ports.md). Write now except valkey/seaweedfs values+manifests (wait for batch 4 item 1). No cluster/helm/tilt until install OK.
- #13 78d12e9 (24 scenarios, 4 files) reviewed: fixes asked = slice tag @S<nn>[a-z]?; edge readiness ignores Valkey (US-22 fail open; default, flagged to supervisor). US-23 drift already fixed by supervisor 39bad12. Pushed …e53b0a6 (not #13).
- builder3 next: #8 DBML setup plan only.
- #13 closed: e7c6200 (edge stays ready, Valkey down) + 54d9a99 (@S<nn>[a-z]?) checked, pushed …82c4e53. All S01–S06 Gherkin done. builder3 at seam (82c4e53), asked supervisor to reset; resumes with #8 plan (npx @dbml/cli question pending in its handover).
- builder1 batch 4 group 1: conventions 4cb3c80 (helm-values HLM-16..21 Valkey/SeaweedFS; kubernetes K8S-19/20 kubeconform), lint ok. Lifted builder2's values gate; passed SeaweedFS heads-up (PVCs not hostPath, affinity "", S3 creds key unconfirmed). builder1 → group 2, then 3.
- Coordinator at ~140k: handover written.
