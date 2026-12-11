# Notes B01 — builder3
- #6: npm gherkin-lint rejected by coordinator; Go gherkin parser v35.1.0 scratch checker verified rules on example, bad copy, parse error. Outline needed 3 steps. Scratch at scratchpad/glint.
- #25: platform feature written, 14 scenarios; platform exempt from @US; scratch checker ok.
- #31: sign-up.feature written, checker ok.
- #37: log-in.feature + access-token-auth.feature written, checker ok.
- #43: refresh-token.feature + log-out.feature written, checker ok on all features. US-02a needs tag regex with trailing letter.
- #49: api-keys.feature (identity) + api-key-auth.feature (edge) written, checker ok. testing.md tag fix 578f322.
- #19: create-todo.feature + view-todo.feature (features/todo), checker ok. Reminder scenarios @wip until S15.
- #13: 4 files (edge/identity health-checks, request-ids), checker ok. Open: @S01b tag rule, Valkey readiness vs fail-open, US-23 story drift.
- #13 follow-ups done: edge stays ready when Valkey down (e7c6200), slice tag @S<nn>[a-z]? (54d9a99). Context 151k: handover written; #8 DBML plan not yet sent.
