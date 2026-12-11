# Report 49 — builder3
Status: done

## What changed
- features/identity/api-keys.feature (new): @S05, 3 Rules, 12 scenarios, @US-03. Create (full key shown once, stored as hash), list (name, prefix, created, last-used; never the key), revoke.
- features/edge/api-key-auth.feature (new): @S05, 2 Rules, 6 scenarios (1 outline), @US-03. Valid key accepted, acts as owner, sees what the owner sees, last-used updated, revoked key refused at once, unknown or malformed key refused.
- docs/plan/testing.md (578f322, separate commit): tag rule now `@US-<nn>[a-z]?`.

## Where things live and why
- Create, list, revoke: features/identity/. identity owns API keys (platform.md); the edge only serves the REST routes.
- Auth by key: features/edge/. The edge calls identity `ValidateAPIKey` on every request.

## How it was verified
Scratch Go checker (gherkin/go v35.1.0, not committed): `ok` on both; no trailing spaces.

## Deviations from the brief and why
- Issue body was a placeholder; scope from US-03 and the global rules.
- Assumptions beyond US-03 text: a key needs a name; a Visitor cannot create keys; a never-used key shows no last-used date; Users never see each other's keys; revoking another User's or an unknown key says "not found" (404 rule); using a key updates last-used; unknown and malformed keys are refused with "told to sign in".
- Not covered: a revoked key still shown in the list (story is silent); revoking twice; key limits per User; rate limits (S19).

## Conventions
Gherkin card GHK-1..19. New phrases for the shared list: "User creates an API key named …", "User sees the full key", "the key … is revoked", "Integration calls a protected endpoint with the key", "Integration holds a key that is <problem>".

## Follow-ups / risks
- "Integration lists todos with the key" depends on S06 routes; step code can use any protected route until then.
- "just used" key for the immediate-revoke scenario needs a step that calls first, then revokes; checks no edge cache (platform.md says none until measured).
- Dropped the scenario "The Integration sees exactly what the owner sees" from api-key-auth.feature (coordinator review): it lists todos, which S06 builds, and S05 depends only on S03. A cross-check of key access to todos belongs to whichever later slice has both. Scenario count in api-key-auth.feature is now 5.
