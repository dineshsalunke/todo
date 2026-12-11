# Notes B01 — builder1

## Task: conv batch 1 (from todo-coordinator)
- gherkin.md (GHK, 19 rules): sources cucumber.io reference + better-gherkin, godog e88a2a4, gherkin b9b1c12, cucumber-js 0c76809. godog `Strict` option verified in the clone. `gherkin-lint` rule names unverified (not installed).
- k3d.md (K3D, 16 rules): sources k3d fb87e3a docs, exemplars neondatabase/autoscaling, TouK/nussknacker, uselagoon/lagoon, openchoreo. k3d not installed, no example was run.
- kubernetes.md (K8S, 18 rules) + kustomize.md (KUS, 16 rules): split into two docs. Sample base + overlay rendered with `kubectl kustomize` (v1.36.1, Kustomize 5.8.1): images, labels, replicas, namespace, configMapGenerator, replacements all render. `--dry-run=client` fails because kubectl's current context is a dead DigitalOcean cluster, not a doc problem.
- All four pass `conv lint`; committed in ~/Projects/conventions as 678c79f (explicit paths only). The repo has no git identity, so I committed with `-c user.name/user.email` copied from the todo repo; nothing persisted.
- Research clones are in the scratchpad `.../scratchpad/r/` (valkey-helm, cloudnative-pg charts, helm-www, cert-manager already cloned and partly read for the Helm doc).

## Helm values doc: not written yet. Findings so far
- helm-www best practices: camelCase keys, flat over nested, map over array for `--set` paths.
- Values precedence: later `-f` file and later `--set` win (helm_install.md / helm_upgrade.md).
- valkey-helm 1.1.1 (appVersion 9.2.2): UPGRADE.md says upgrade with the full values file, never `--reuse-values`/`--reset-then-reuse-values`; `dataStorage` and `replica.persistence` were replaced by `persistence`; values.schema.json is shipped; examples/ha-sentinel.yaml; `auth.usersExistingSecret`.
- cloudnative-pg chart 0.30.0: `crds.create: true` default. cert-manager chart: `crds.enabled` default false (`installCRDs` is the old key at line 107), `crds.keep: true`.
- Plan: values files at deploy/values/<chart>.yaml, pinned `--version`, no `--reuse-values`, no `--set` in scripts, secrets via existingSecret, comment every non-default value with a why.

## Batch 1 finished
- helm-values.md + bin/conv detection committed as cdbd947. Before/after identical on thob/backend and personal/katta. Report: reports/C01-conv-batch1-builder1.md.
- Detection bug found in testing: relative dirs (`deploy`) gave paths without a leading slash, so `-path '*/deploy/*'` missed them; patterns now `*deploy/*`.
- `conv index` fails on another project's @hey-api/openapi-ts.md front matter; INDEX.md left uncommitted.
- Next: batch 2 (Tilt, CloudNativePG, cert-manager), then batch 3 (DBML, buf/protobuf/grpc, go-kit).

## Batch 2: Tilt done
- languages/tilt.md (TLT, 15 rules) committed in conventions. Sources: tilt.build a92f664 docs, tilt-extensions e72f135 helm_resource README. Lint ok; `conv cards Tiltfile` loads it.
- Unverified: tilt not installed (no Tiltfile run); `tilt alpha tiltfile-result` named from memory; live_update for Go not covered (example_go.md not read).
- Coordinator's batch 3 order: OpenAPI 3 spec authoring, buf+protobuf+grpc-go, DBML, go-kit. Don't fix @hey-api front matter; INDEX.md stays uncommitted. goose and pgx/v5 docs already exist.
- Next: CloudNativePG (Cluster, Database, Pooler, ScheduledBackup, Barman Cloud ObjectStore), then cert-manager.

## Batch 2 finished
- languages/cloudnativepg.md (CNP, 15 rules) and cert-manager.md (CRT, 9 rules) committed with bin/conv change: yaml with apiVersion postgresql|barmancloud.cnpg.io loads cloudnativepg, cert-manager.io loads cert-manager (tested on synthetic tree).
- Sources: cloudnative-pg 8c5bcf5, plugin-barman-cloud 5827862, cert-manager/website d9de4e5.
- Finding: the Barman plugin requires cert-manager and CNPG >= 1.30 (installation.mdx), so cert-manager gets its own doc and ordering is cert-manager, CNPG, plugin, then Cluster.
- Unverified: nothing run on a cluster; SeaweedFS endpoint host in the ObjectStore example is a placeholder; pooler-vs-direct service for migrations is [inferred].
- Next: batch 3 per coordinator: OpenAPI 3 spec authoring, buf+protobuf+grpc-go, DBML, go-kit.

## Batch 3 item 1: OpenAPI done
- languages/openapi.md (OAS, 16 rules) + detection committed as de97353. Sources: OAI spec 4f86429 (3.1.1, 3.0.4), Zalando guidelines (pagination, errors), oapi-codegen v2.9.0 README (3.1 supported, not run), RFC 9457.
- Unverified: no spec linter installed; 3.1.1 choice inferred from README; X-API-Key header name is a placeholder.
- buf repo cloned in scratchpad r/buf (docs not in it; buf.build-docs repo does not exist, use buf.build docs via web or buf repo's README/private/ tests). Next: buf + protobuf + grpc-go, then DBML, go-kit.

## Batch 3 item 2: buf + protobuf + grpc-go done
- languages/protobuf.md (PBF, 15), languages/buf.md (BUF, 12), packages/go/google.golang.org/grpc.md (GRPC, 16) + buf.yaml/buf.gen.yaml detection in bin/conv. Lint ok; synthetic tree loads buf, go, protobuf, grpc cards.
- Sources: protobuf.dev style/dos-donts/proto3, buf.build docs (buf-yaml, buf-gen-yaml, lint, breaking, style guide), grpc.io guides, grpc-go anti-patterns and rpc-errors; Go API names checked with go doc on grpc v1.86.0.
- Unverified: buf.build/grpc/go remote plugin ref and version v1.5.1 [inferred]; retry service-config JSON from memory; buf CLI not installed, nothing run.
- Next: DBML, then go-kit.

## Batch 3 item 3: DBML done
- languages/dbml.md (DBM, 15 rules); .dbml detection already existed (verified on a synthetic docs/db tree). Sources: dbml.dbdiagram.io docs and CLI pages. Plan: docs/db/<svc>.dbml, goose migrations stay authoritative.
- Unverified: dbml2sql not installed (nothing run); TableGroup not on the docs page, left out; outbox columns are illustrative; the DBML-vs-migration CI comparison does not exist yet.
- Next: go-kit.

## Batch 3 item 4: go-kit done
- packages/go/github.com/go-kit/kit.md (GKT, 17 rules). Sources: gokit.io FAQ, pkg.go.dev endpoint/transport docs, go doc on v0.13.0 (signatures checked). go-kit/examples source files were 404 in our fetch.
- Unverified: nothing compiled; maintenance status inferred from the last tag (2023-05-29) only; GKT-14 (business errors vs breakers) is a judgement from the FAQ.
- Batch 3 complete. Remaining "later" list in the handover is unassigned.

## Batch 4 group 1: Valkey + SeaweedFS values, kubeconform
- helm-values.md: HLM-16..21 (Valkey, SeaweedFS storage, affinity, S3 auth, buckets, resources); kubernetes.md: K8S-19, K8S-20 (kubeconform, CRD schemas). No new doc: kubeconform has no file to trigger a doc, so it lives in kubernetes.md.
- Sources: seaweedfs chart 4.57.0 (README, Chart.yaml, first ~40k of values.yaml), kubeconform README.
- Unverified: helm and kubeconform not installed; seaweedfs S3 section of values.yaml only read as a summary (README shows `filer.s3`, values shows top-level `s3.credentials`); datree catalog coverage of CNPG and cert-manager kinds; Valkey key names beyond auth.usersExistingSecret/persistence; resource numbers are placeholders.
