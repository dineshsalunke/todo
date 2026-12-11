# Report 19 — builder3
Status: done

## What changed
- features/todo/create-todo.feature (new): @S06, 6 Rules, 20 scenarios (1 outline), @US-05. Title required; optional fields; priority low/medium/high, default medium; project and tags must be the User's (422 by meaning "invalid"); due date schedules a reminder (2 scenarios tagged @wip); sign-in required.
- features/todo/view-todo.feature (new): @S06, 3 Rules, 7 scenarios, @US-06. Own todo with all fields; another User's, deleted and missing todo are all "not found" with the same answer; sign-in required.

## How it was verified
Scratch Go checker (gherkin/go v35.1.0, not committed): `ok` on both; no trailing spaces.

## Deviations from the brief and why
- The issue's Outputs names features/todos/create-and-view-todo.feature (one file). I used features/todo/ (area = owning service, as the coordinator said) and two files, one goal each (GHK-1).
- Reminder scenarios are tagged @wip: the notification service and outbox arrive in S15, so they cannot pass at S06. Remove the tag when S15 lands.
- Assumptions beyond US-05/06 text: a blank title is refused; a new todo is not done; a due date that is not a date is refused; priority outside the three is refused; a project or tag that does not exist is refused like one that is not the User's; a missing todo gives the same answer as another User's; Visitor must sign in.
- Not covered: title length limits, description length, due dates in the past, duplicate todos.

## Conventions
Gherkin card GHK-1..19. New phrases for the shared list: "User creates a todo titled …", "User gets the todo …", "User views the todo …", "User is told the <field> is invalid", "both answers carry the same message".

## Follow-ups / risks
- Projects and tags are created by later slices (S09, S10 or similar); S06 step code must seed them directly or use test data until those exist. The scenarios with a project or tag will fail to run in S06 otherwise. Coordinator to decide: seed in step code, or tag those 5 scenarios @wip until the project and tag slices land.
- "a deleted todo" needs seeded state (delete slice comes later).
- "with every optional detail" is a step-code default set.
- Tagged 7 scenarios @wip (6 in create-todo, 1 in view-todo) that need projects or tags, removed by S09 (#67) and S11 (#79). Earlier counts said 5; the real number is 7. The 2 reminder scenarios stay @wip until S15 (#103).
