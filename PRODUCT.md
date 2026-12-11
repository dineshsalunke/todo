# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Review artifacts are single self-contained HTML files in `docs/artifacts/`: inline CSS and JS, no CDN, no hosted fonts, no build step. They open from disk and work offline. They are never published to any hosted artifact service.

## Users

The project lead and their engineering team. They know Go and HTTP APIs. They open the review artifacts on a laptop or desktop during planning and design reviews. They use them to check scope, order and design before work is handed to fleet workers (parallel Claude sessions).

## Product Purpose

A multi-user todo REST API in Go, built with go-kit, SQLite, Valkey and MinIO. The review artifacts make the plan visible: backlog of vertical slices, architecture, Gherkin features, DBML schema. Success means the team can see what is being built, in what order, and what depends on what, without reading the markdown sources.

## Positioning

Work is planned up front and delivered as vertical slices. Each slice moves through a fixed pipeline: Gherkin features → OpenAPI spec and codegen → DBML → e2e tests → implementation. The artifacts show that pipeline, not a generic task board.

## Operating Context

- Source of truth is markdown in `docs/plan/` (features, stories, backlog) and GitHub issues in a private repo.
- Milestones: M1 Core, M2 Collaboration, M3 Media, M4 Recurring.
- 35 slices (S01–S35), each mapped to user stories (US-xx) and dependencies.
- Each slice is a parent GitHub issue with one sub-issue per pipeline stage.
- Fleet workers take slices in parallel lanes (auth, todos, finding todos, reminders).

## Capabilities and Constraints

- Artifacts are local files only. No external requests of any kind.
- Content must match the markdown sources; artifacts do not invent scope.

## Evidence on Hand

- `docs/plan/features.md`, `docs/plan/stories.md`, `docs/plan/backlog.md`, `PLAN.md`.
- No issue numbers exist yet for the slices; artifacts must not invent them.

## Product Principles

- Show order and dependencies first; detail on demand.
- One slice is one shippable unit, end to end.
- The plan is reviewed by people who will build it; precision over persuasion.
