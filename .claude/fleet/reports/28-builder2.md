# Report #28 — builder2 (S01 e2e tests: Local platform)
Status: done (tests written and run only against "no platform"; the pass run belongs to #29)

## What changed
- go.mod, go.sum: module github.com/dineshsalunke/todo, one dependency, godog v0.16.0. Owned by builder2 until S01b.
- test/e2e/platform/ (build tag `e2e`, package platform_test):
  - suite_test.go: `TestFeatures`, godog strict, reads ../../../features/platform, one `world` per scenario, cleanup hook.
  - kubectl_test.go: `kubectl --context k3d-todo` helper, `getJSON`, `poll`.
  - world_test.go, manifests_test.go, names_test.go: scenario state, probe/backup/restore manifests, constants.
  - ingress / database / storage / backup / netpol `_steps_test.go`: one per Rule.
- Run: `go test -tags e2e -count=1 ./test/e2e/platform` (needs kubectl and the cluster; without the tag nothing runs).

## How it was verified
- `gofmt -l test` empty; `go vet -tags e2e ./...` clean; `golangci-lint run --build-tags e2e ./...` 0 issues.
- Run with no cluster (context k3d-todo absent): `20 scenarios (20 failed)`, `85 steps (20 failed, 65 skipped)`; every failure is the Background step "the local cluster is running" (`context was not found for specified context: k3d-todo`). Zero undefined, zero pending, so strict mode is satisfied.
- The step bodies themselves are NOT proven yet: no cluster existed, so nothing past the Background step ran. They are proven only when #29 passes them.

## Contract #29 must satisfy (names I had to assume beyond the fixed set; change the test constants if #29 differs)
- Namespace `todo`, context `k3d-todo`, ingress host ports 14101 (HTTP) / 14102 (HTTPS), ingress class `traefik`.
- TLS: Certificate `ingress-tls` in `todo` (Ready), secret `ingress-tls` with `ca.crt`, annotation `cert-manager.io/certificate-name`, DNS name `localhost`, served by Traefik on 14102.
- CNPG Cluster `todo-db`; `Database` resources named identity, todo, notification, media (`spec.name`), owner = role of the same name; password in secret `<service>-db` key `password`; other roles have no CONNECT on a database (error must contain "permission denied").
- Valkey pod label `app.kubernetes.io/name=valkey`, no auth, `valkey-cli` in the container.
- SeaweedFS S3 at `http://seaweedfs-s3:8333` in `todo`; buckets `media`, `backups`; secrets `s3-media`, `s3-backups`, `s3-admin` (keys `access-key`, `secret-key`); media creds must be refused on `backups`; admin lists both buckets.
- Backups: ObjectStore `backups-store`, plugin `barman-cloud.cloudnative-pg.io`, server name `todo-db`, cluster condition `ContinuousArchiving`; objects under `todo-db/base/` and `todo-db/wals/`.
- NetworkPolicies: deny-all in `todo`; pods labelled `app.kubernetes.io/name=media` may reach SeaweedFS S3 and DNS (the aws-cli test pod uses that label); an unlabelled pod cannot reach `todo-db-rw:5432`; `identity` accepts port 9090 only from pods labelled `edge` in `todo`, not from Traefik (kube-system); the `edge` label may egress to port 9090.
- Test images (pulled by the cluster): traefik/whoami:v1.10.3, postgres:17-alpine, curlimages/curl:8.11.1, amazon/aws-cli:2.22.35 (all verified with `docker manifest inspect`).

## Deviations from the brief and why
- Created go.mod in S01, not S01b, as approved (godog needs it). `go mod init` created it; the `go 1.27.3` line is what Go wrote.
- The cert scenario's Given also deploys the probe workload, so the Then can check its answer.
- Randomize not set: scenarios are independent, run in file order.

## Conventions
- go, godog, general cards followed. Deviations: GEN-17 (kebab-case file names) does not fit Go's `_test.go` suffix; files use Go's snake_case. One `//nolint:errcheck` with a reason on the body close (GO-1).
- Names like `e2e-...` are test fixtures, not secrets. Passwords are read from secrets at run time and passed to `psql` through `env` inside the pod.

## Follow-ups / risks
- Cleanup deletes everything labelled `e2e=true` across namespaces (pods, deployments, services, ingresses, networkpolicies, Backups, Clusters). A Cluster or Backup that is not labelled will be left behind.
- Several steps wait up to 5 minutes (`waitTimeout`) and `poll` 2 minutes; a full run against a healthy cluster is slow (restore scenario most).
- `kubectl exec` into the primary for SQL means no host Postgres client is needed, but a failed exec can look like a denied connection; the deny steps require the text "permission denied" (DB) or "exit code" (network) to limit false passes.
