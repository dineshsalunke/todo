# Report 6 — builder3
Status: done

## What changed
- docs/plan/testing.md (new): Gherkin section with layout, tags, 15 style rules, shared phrases, worked example (US-01 Sign up), lint rules marked "enforced from S01b".

## How it was verified
Throwaway Go program in the scratchpad (own module, cucumber gherkin/go v35.1.0, not committed) implementing the lint rules. The worked example was extracted from testing.md.
- Worked example: `ok`, exit 0.
- Deliberately bad copy: exit 1, 11 findings: no @S tag, no @US tag, 6 steps, first person, URL/JSON/status code in step, When after Then, tag @foo not allowed, 1-step scenario.
- Real parse error (Feature inside Feature): exit 1, `parse: Parser errors: (5:3) expected: #EOF, ... got '  Feature: y'`.
- A line with no colon (`Scenario` alone) is not a parse error in Gherkin (it is description text), so rule 1 alone does not catch it.

## Deviations from the brief and why
- Coordinator dropped npm gherkin-lint (new dependency, cannot enforce @US-nn). Lint is the Go tool in S01b; no lint command is committed today.
- Example kept in the guide only; S02 owns features/identity/sign-up.feature.
- Fixed in review of own draft: Scenario Outline had 2 steps (breaks 3-5), added a Given.

## Conventions
Gherkin card read directly (conv cards cannot see .feature yet). Scratch Go tool not committed, so no Go cards applied. conv reports no doc for go:github.com/cucumber/gherkin/go/v35: needs one before tools/gherkinlint in S01b.

## Follow-ups / risks
- S01b: build tools/gherkinlint (rules in testing.md), conventions doc for the cucumber gherkin Go parser, CI step. Scratch source: /private/tmp/claude-501/s/271933272778/scratchpad/glint/main.go (~110 lines, may be cleared).
- Rule "no bare three-digit status codes" regex flags any 100-599 number in a step (e.g. "250 characters"); tool needs an allowlist or a narrower rule.
- Rule "no / paths" flags "and/or"-style text only if between word characters; check against real features.
