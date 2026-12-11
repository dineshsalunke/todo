# Testing

## Gherkin

Every slice describes its behaviour in a Gherkin feature file before any API or code exists. The file is the shared contract between the user story, the e2e test and the implementation. Stories live in [stories.md](stories.md); slices in [backlog.md](backlog.md).

### Layout

- One feature per file: `features/<area>/<kebab-slug>.feature`.
- `<area>` is the owning service (`identity`, `edge`, `todo`, `notification`, `media`) or `platform` for cluster behaviour.
- The slug names the user's goal: `sign-up.feature`, `create-todo.feature`.
- Step code lives with the e2e tests, not in `features/`.

### Tags

| Tag | On | Meaning |
|---|---|---|
| `@S<nn>[a-z]?` | Feature | The slice that owns the file (`@S02`, or `@S01b` when the slice ID has a letter). |
| `@US-<nn>[a-z]?` | Scenario | The user story the scenario proves (`@US-01`, or `@US-02a` when the story ID has a letter). Required on every scenario, except under `features/platform/` (no stories; the Feature's `@S<nn>` is enough). |
| `@wip`, `@slow` | Scenario | Filtering only: work in progress, or too slow for the quick run. |

A scenario that covers two stories carries both tags. Tags never carry behaviour.

### Style rules

Short form of the gherkin conventions card. Rule IDs are in brackets.

1. One `Feature` per file, named for the user's goal; the description under it is 1-3 lines [GHK-1, GHK-17].
2. Steps are declarative: what a person or the system does and sees. No URLs, JSON fields, SQL, status codes or UI mechanics [GHK-2, GHK-13].
3. A scenario title is one plain sentence about one behaviour [GHK-3].
4. One `When` per scenario, then `Then` steps for that one outcome. Order is `Given`, `When`, `Then`, never a `When` after a `Then` [GHK-4, GHK-5].
5. 3-5 steps per scenario. Move shared detail into a named step [GHK-6].
6. Third person, using the glossary roles: `Visitor`, `User`, `Integration`, `Collaborator`, `Operator`. Never `I` [GHK-7].
7. Name people by archetype (`Free Frieda`), never `user1` [GHK-8].
8. Use `Rule:` when a feature has more than one business rule; the Rule text states the rule [GHK-9].
9. `Background` is at most 4 lines that every scenario needs [GHK-10].
10. `Scenario Outline` only when the steps are identical and only values change [GHK-11].
11. Give values that matter by name; hide incidental values in step code [GHK-12].
12. Reuse one phrase per meaning across all features [GHK-15]. Check the phrase list below first.
13. Two-space indent, `Feature` at column 0, one blank line between scenarios, no tabs, no trailing spaces [GHK-16].
14. Docstrings and tables only for payloads the scenario is about, and short [GHK-18].
15. godog runs in strict mode: an undefined, pending or ambiguous step fails the run [GHK-19].

### Shared phrases

Reuse these exact phrases. Add a new one here in the same commit that first uses it.

| Meaning | Phrase |
|---|---|
| Error, by meaning | `<Role> is told the <thing> was not found` / `is already taken` / `is not allowed` / `is invalid`; `<Role> is told to sign in` |
| Success | `<Role> gets the <thing>` |
| Hidden data | `<Role> does not see <thing> in the response` |
| Existing state | `a User named <archetype> exists` / `<archetype> has a todo titled "<title>"` |
| Auth | `<Archetype> is signed in` |

The step code maps these to HTTP codes (404 not found, 409 taken, 401 not signed in, 422 invalid).

### Worked example

US-01 Sign up, as the identity slice would write it.

```gherkin
@S02
Feature: Sign up
  A Visitor signs up with an email and a password to keep their own todos.

  Rule: An email belongs to one account, whatever its letter case

    @US-01
    Scenario: Visitor signs up with a new email
      When Visitor signs up as "frieda@example.com" with a valid password
      Then Visitor gets an account
      And Visitor does not see the password in the response

    @US-01
    Scenario: Visitor cannot reuse an email in another letter case
      Given a User exists with the email "frieda@example.com"
      When Visitor signs up as "Frieda@Example.com" with a valid password
      Then Visitor is told the email is already taken

  Rule: A password is at least 8 characters

    @US-01
    Scenario Outline: Visitor cannot sign up with a short password
      Given no User exists with the email "frieda@example.com"
      When Visitor signs up as "frieda@example.com" with the password "<password>"
      Then Visitor is told the password is invalid

      Examples:
        | password |
        | short    |
        | 1234567  |
```

Why it reads this way: the `Rule:` blocks state the two business rules, each scenario proves one outcome, the 409 and 422 codes stay in step code, and the `@US-01` tags tie every scenario to its story.

### Lint rules

Enforced from S01b by a Go tool at `tools/gherkinlint`, built on the cucumber Gherkin parser and run in CI. Until then, check files by hand against this list.

1. The file parses as valid Gherkin.
2. Path is `features/<area>/<kebab-slug>.feature`, one Feature per file.
3. Every Scenario and Scenario Outline carries an `@US-<nn>[a-z]?` tag (files under `features/platform/` are exempt); every Feature carries `@S<nn>[a-z]?`.
4. Only `@S`, `@US-`, `@wip` and `@slow` tags appear.
5. Steps are third person: no `I`, `my`, `me`.
6. Steps contain no URLs, no `/` paths, no JSON braces, no SQL keywords and no bare three-digit status codes.
7. A Scenario has 3-5 steps and no `When` after a `Then`.
8. Two-space indent, no tabs, no trailing spaces.

The e2e run uses godog strict mode, so an undefined or ambiguous step fails the build.
