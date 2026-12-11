# Report #24 — builder2
Status: done
## What changed
- docs/ports.md: block 14100–14119, 11 named slots (k3d API, Traefik HTTP/HTTPS, registry, Tilt UI, Postgres, Valkey, SeaweedFS S3 and filer, Jaeger, VictoriaMetrics) and 9 spares, plus the one-line rule.
## How it was verified
- Before: `lsof -iTCP -sTCP:LISTEN -nP` showed listeners on 80, 443, 2019, 5000, 5191, 7000, 7463, 8091, 8790, 8791, 9222, 27036, 47204 and ephemeral ports 52xxx–64xxx. `docker ps`: drishti-postgres 127.0.0.1:47204->5432. k3d not installed.
- After: lsof on each of 14100–14119 returned nothing; docker ps shows none of them. No other ports.md exists under ~/Projects; a grep for the numbers hit only data files.
## Deviations from the brief and why
- None. Conventions: `conv cards docs/ports.md` loaded the general card only; GEN rules apply to code, nothing relevant to a table.
## Follow-ups / risks
- The platform stage must use these exact ports in the k3d config and Tiltfile.
- Another fleet could pick 14100+ later; the file in this repo is the only claim.
