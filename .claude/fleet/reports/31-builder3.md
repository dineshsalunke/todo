# Report 31 — builder3
Status: done

## What changed
- features/identity/sign-up.feature (new): @S02, 5 Rules, 10 scenarios (3 of them outlines), all @US-01.
  - Account created; password not in response; hash not in response; lead time starts at 15 minutes.
  - Password stored only as a hash.
  - Taken email in three letter cases (outline); refused sign-up leaves the first account unchanged.
  - 8-character password accepted; short passwords refused (outline).
  - Malformed email refused (outline).

## How it was verified
Scratch Go checker (gherkin/go v35.1.0, not committed): `ok`, exit 0. No trailing spaces.

## Deviations from the brief and why
- Issue body was a placeholder; scope taken from US-01 and testing.md.
- Added beyond US-01's text, flagged as assumptions: malformed email is refused as invalid; a refused sign-up leaves the first account unchanged. Drop them if the user disagrees.

## Conventions
Gherkin card GHK-1..19; shared phrases from testing.md. New phrases to add to the shared list when S02 e2e is written: "Visitor does not see the password hash in the response", "the new User has a reminder lead time of 15 minutes", "no account is created".

## Follow-ups / risks
- Step code (#33-ish e2e stage) needs a way to read the stored hash and the lead time: either a test-only identity read path or a database check.
- "A valid password" is a step-code default; pick one satisfying the 8-character rule.
