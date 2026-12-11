# Report #24 tools check — builder2
Status: done (read-only; nothing installed)

## Tools for S01 (Local platform) and S01b (Walking skeleton)
Plan versions come from docs/plan/platform.md §5. "Brew" is the stable version `brew info` reports today.

| Tool | Needed for | Plan pin | Installed here | Brew formula (version) |
|---|---|---|---|---|
| go | all Go code | none | yes, 1.27.3 darwin/arm64 | have |
| docker | k3d nodes, image builds | none | yes, Docker Desktop 29.6.2 | have |
| kubectl | apply, logs, port-forward, built-in Kustomize 5.8.1 | none | yes, 1.36.1 (`/usr/local/bin`, not brew) | have |
| k3d | the cluster | none (pushed 2026-12-04) | MISSING | `k3d` (5.9.0) |
| helm | Valkey, SeaweedFS, CNPG operator, cert-manager charts | pin charts (Valkey `valkey-io/valkey-helm` 1.1.1) | MISSING | `helm` (4.3.3) |
| tilt | dev loop, migrate Job ordering | v0.38.0 | MISSING | `tilt` (0.38.0, matches) |
| kustomize (standalone) | optional; `kubectl kustomize` is enough | none | not needed | `kustomize` (5.8.3) if wanted |
| buf | proto lint and codegen (S01b) | none | MISSING | `buf` (1.76.0) |
| oapi-codegen | OpenAPI strict server (S01b) | v2.9.0 | MISSING | no formula: `go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0` |
| protoc-gen-go, protoc-gen-go-grpc | Go proto stubs, if not using buf remote plugins | none | MISSING (protoc itself is installed, version not checked; not needed with buf) | `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest` and `google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest`; pin when S01b decides |
| goose | migrations (S01b migrate Job) | none | MISSING | `goose` (3.30.2); also a library in the migrate Job image |
| k6 | load tests (later slices) | none; k6-operator v1.8.0 in cluster | MISSING | `k6` (2.4.0) |
| ctlptl | optional: cluster plus local registry for Tilt | none | MISSING | `ctlptl` (0.9.6); skip if k3d `--registry-create` is enough |
| cmctl | optional: check cert-manager | none | MISSING | `cmctl` (2.6.2) |
| kubectl-cnpg plugin | optional: CNPG status, backup, restore checks | none | MISSING | `kubectl-cnpg` [unchecked: not queried] |
| psql | check Postgres through the port-forward | none | MISSING | `libpq` (keg-only, needs PATH) [unchecked] |
| valkey-cli | check Valkey | none | MISSING | `valkey` [unchecked] |
| aws cli | S3 checks against SeaweedFS | none | yes (`/opt/homebrew/bin/aws`) | have |
| golangci-lint, jq, gh, ffmpeg | lint, JSON, GitHub, thumbnailer tests | none | yes, all | have |

Install list for the user's OK (required): `brew install k3d helm tilt buf goose k6`, then `go install` for oapi-codegen v2.9.0 (and the two protoc plugins when S01b settles codegen).
Optional: `ctlptl cmctl libpq valkey kubectl-cnpg`.
Note: a Homebrew `kubernetes-cli` (1.37.4) would clash with the existing `/usr/local/bin/kubectl`; leave kubectl alone.

## Docker resources
- Docker Desktop VM: 10 CPUs, 7.75 GiB memory (`docker info`). Host: 10 CPUs, 16 GiB.
- Already in the VM: `drishti-postgres` (another project) using 142 MiB, up 7 days. Five stopped containers (prehoto-postgres, aps-inngest, minio, valkey, mysql) use no memory but their volumes stay.

## Will it fit? [inferred, not measured]
Rough working-set estimates for one k3d cluster (1 server, 1–2 agents), single instances:

| Component | Est. memory |
|---|---|
| k3s server and agent overhead (incl. Traefik, CoreDNS, metrics) | 0.8–1.0 GiB |
| CNPG operator | 0.1 GiB |
| Postgres cluster, 1 instance (2 instances ~ double) | 0.4–0.6 GiB |
| Valkey | 0.1 GiB |
| SeaweedFS (master, volume, filer, S3) | 0.4–0.6 GiB |
| cert-manager (3 pods) | 0.2 GiB |
| Jaeger all-in-one, VictoriaMetrics | 0.3–0.4 GiB |
| k6-operator, when used | 0.1 GiB |
| Six Go services at 2 replicas, plus migrate Jobs | 0.5–1.0 GiB |
| Total | about 3–4.5 GiB |

- 7.75 GiB is enough for 1 Postgres instance with room to spare. With 2 instances and all replicas it is about 5 GiB; still fits, but a k6 run on top gets tight.
- Tilt image builds and the other project's Postgres share the same VM.
- Disk and CPU were not measured; 10 CPUs is plenty for dev.
- Recommendation: keep 1 Postgres instance for plain dev, 2 only when testing failover, and measure real usage with `docker stats` after S01 lands.

## Deviations and follow-ups
- None. Versions "unchecked" above were not queried to keep the task short.
- Follow-up: the open question "1 or 2 instances per cluster in k3d" can be answered with the numbers above (1 by default).
