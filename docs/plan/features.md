# Features

Agreed in the v1 brainstorm, including the milestone split at the end.

## Accounts and access
- Sign up and log in with email and password. Passwords are hashed.
- JWT access tokens plus rotating refresh tokens for users. Log out revokes the refresh token.
- API keys for third-party integrations. A user can create, list and revoke their own keys.
- Every todo and project has one owner. Todos are private by default: only the owner, and people it is shared with, can see them.

## Todos
- Create, read, update and delete todos. Mark a todo done or not done.
- **Soft delete.** A deleted todo is hidden from normal reads but kept in the database.
- Fields: title, description, due date, done flag, **priority** (low, medium, high), project, **tags**.

## Projects
- Create, read, update and delete projects. A todo can belong to one project.
- **Soft delete.** Soft-deleting a project also soft-deletes all its todos.

## Tags
- Users create their own tags and put any number of them on a todo.
- Filter todos by tag.

## Checklists
- Every todo can have a checklist: a list of items, each with **text and a done flag** only.
- Add, edit, check, uncheck, reorder and delete items.

## Attachments (media)
- Attach images, videos, documents and other files to a todo.
- Limits: **at most 10 files and 100 MB in total per todo.**
- Allowed types: **media (images, videos, audio) and documents** only. Everything else is rejected.
- Files are stored in **SeaweedFS** (S3-compatible). Postgres keeps only the details (name, type, size, owner, storage key).
- Uploads and downloads use **pre-signed links**: the API hands out a short-lived link, and the client sends the file straight to SeaweedFS.
- **Thumbnails** for images and videos are made in the background by the job queue. Video thumbnails need ffmpeg in the worker.
- List, download and delete a todo's attachments.

## Sharing
- An owner can share a **todo** or a **whole project** with any registered user, **by invite**.
- Each share has a role: **view** or **edit**.
- A todo inside a project is shared only through its project, never on its own.
- The owner can see who something is shared with, change the role and stop sharing.
- Shared todos and projects show up for the people they are shared with.

## Finding todos
- **Filter:** by project, tag, priority, done state and due date range.
- **Sort:** by due date, priority, created date and updated date.
- **Search:** on title and description.
- **Cursor pagination** on every list endpoint.

## Due-date reminders
- Send a reminder ahead of a todo's due date, using the user's **lead time**: a per-user default of **15 minutes**, which the user can change.
- Built on a **notifier abstraction** (one interface, many channels), so new channels can be added later.
- First channels: **webhook** and **log**.
- Run through the job queue (see the job queue research spike).

## Caching and rate limiting (Valkey)
- Cache hot reads.
- Rate limit per user and per API key.

## Operations
- Health check (liveness) and readiness check per service (checks the service's Postgres database, Valkey and, for media, SeaweedFS).
- Structured logs with request IDs.
- Distributed tracing with spans.
- Lightweight metrics. Research alternatives to Prometheus.

## Recurring todos (good to have)
- Repeat a todo daily or weekly.

## Notes (not planned yet)
- Idempotency keys on create.
- ETags and conditional requests.
- Bulk operations.

## Proposed milestones

| Milestone | Contents | Why this order |
|---|---|---|
| **M1 Core** | Accounts (JWT, API keys), todos (priority, tags), projects, finding todos, reminders, caching and rate limiting, operations | A usable single-user API. Brings in the job queue early, through reminders. |
| **M2 Collaboration** | Checklists, sharing todos and projects (view, edit) | Sharing changes every access check, so it goes in once the core is stable. |
| **M3 Media** | Attachments on SeaweedFS, pre-signed links, image and video thumbnails | Adds SeaweedFS and ffmpeg, the heaviest new pieces. Reuses the job queue from M1. |
| **M4 Recurring** | Daily and weekly recurring todos | Good to have. |

Milestone split agreed.
