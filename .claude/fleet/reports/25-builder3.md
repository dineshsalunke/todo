# Report 25 — builder3
Status: done

## What changed
- features/platform/local-platform.feature (new): @S01, 5 Rules, 14 scenarios (ingress and TLS via cert-manager, CNPG cluster with one database and role per service incl. cross-access denied, Valkey, SeaweedFS and a separate backup bucket, backup / WAL archive / restore into a new cluster, NetworkPolicies).
- docs/plan/testing.md: features/platform/ exempt from @US-nn (tag table + lint rule 3), approved by coordinator.

## How it was verified
Scratch Go checker (gherkin/go v35.1.0, not committed): `ok`, exit 0 on the feature. Before the platform exemption it reported only "no @US-<nn> tag" for all 14 scenarios, and nothing else.

## Deviations from the brief and why
- No @US tags (S01 has no stories); exemption agreed with coordinator.
- Probe workloads stand in for edge and identity (agreed); noted in the feature description for S01b.
- Host ports are not named in scenarios; steps use names only.

## Conventions
Gherkin card followed (GHK-1..19); outlines used only for value-only variation (4 services; 4 role/database pairs).

## Follow-ups / risks
- e2e smoke (#28) must define step code for: probe workload, marker row, backup / restore, "not allowed" (SQL permission denied) and "refused" (connection refused).
- "Database changes are archived" depends on WAL archive timing; the step needs a wait with timeout.
- Unmeasured: Barman backup/restore on SeaweedFS (spike in S01).
