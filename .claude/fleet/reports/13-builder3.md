# Report 13 — builder3
Status: done

## What changed
- features/edge/health-checks.feature (5 scenarios), features/identity/health-checks.feature (5): @S01b, @US-23. Liveness while the process is up and independent of dependencies; readiness needs every dependency, names the failing check; no sign-in needed.
- features/edge/request-ids.feature (10), features/identity/request-ids.feature (4): @S01b, @US-24. ID created or kept, differs per request, present on refused requests; one JSON log line per request; secrets never logged; the ID travels from edge to identity.
- 24 scenarios in 4 files. Commit also carries the #19 report line from bb87d93's follow-up only if listed there; this commit is for #13 files.

## How it was verified
Scratch Go checker (gherkin/go v35.1.0, not committed), tag regexes now `@S<nn>[a-z]?` and `@US-<nn>[a-z]?`: `ok` on all 4 files, and on every other feature file in features/. No trailing spaces.
- The checker first flagged the example request ID "frieda-123" because its bare three-digit status-code rule matches "123". I renamed the example to "frieda-abc". The same false positive is listed as a follow-up in report 6: tools/gherkinlint needs a narrower rule.

## Deviations from the brief and why
- The issue (#13) is titled S01, parent #12, and names features/ops/walking-skeleton.feature. Per coordinator: this is S01b; area is the owning service, so four files in features/edge/ and features/identity/ (one goal each).
- Slice tag: testing.md says `@S<nn>`; S01b needs `@S<nn>[a-z]?`. I used @S01b and did NOT edit testing.md (coordinator asked to wait). Proposed fix: same one-line change as the US tag in the tag table and lint rule 3, and the tool regex.
- Story drift: US-23 in stories.md still says SQLite and MinIO; I wrote readiness against Postgres and Valkey (platform.md). US-23 also says 200 and 503; scenarios say ready / not ready by meaning. Suggest the story be updated (owner: whoever edits stories.md).
- Assumptions beyond the story text: liveness does not depend on dependencies; readiness names the failing check (story: "names the failing check"); the edge's readiness checks Valkey only, identity's checks Postgres and Valkey; a refused request still carries a request ID; two requests get different IDs; the edge logs one line per request.
- Conflict to resolve: US-22 says the edge fails open when Valkey is down, yet readiness here says the edge is not ready when Valkey is down (US-23 text). If Valkey down should NOT take the edge out of rotation, edge readiness should skip Valkey and that scenario flips. Coordinator to decide.
- @wip: the password-is-not-logged scenario until S02 (sign-up) exists.
- Identity speaks gRPC only, so "checks if identity is alive" needs a gRPC health call or a side HTTP port in step code (decided in S01b's implementation stage).
- Not covered: the edge-to-identity call itself (a scenario "Visitor makes a call that reaches identity" uses an S01b-specific route the OpenAPI stage will define); SeaweedFS readiness (M3).

## Conventions
Gherkin card GHK-1..19. New phrases for the shared list: "Operator checks if <service> is alive / ready", "Operator sees <service> is alive / ready / not ready", "the response carries a request ID", "no log line contains …", "Operator sees the failing check …".

## Follow-ups / risks
- Edge readiness vs fail-open decision above.
- Step code needs a way to take Postgres or Valkey down and up in the cluster for the readiness scenarios, and to read service logs (kubectl logs or a log sink).
