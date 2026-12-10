# Features

Agreed in the v1 brainstorm. **M1** is the first build milestone. **Later** is planned but not in M1. **Note** means an idea kept for later, not yet planned.

## M1: must have

### Accounts and access
- Sign up and log in with email and password. Passwords are hashed.
- JWT access tokens for users.
- API keys for third-party integrations. A user can create, list and revoke their own keys.
- Every todo and project has one owner. Todos are private by default: only the owner sees them, unless shared.

### Todos
- Create, read, update and delete todos. Mark a todo done or not done.
- **Soft delete.** A deleted todo is hidden from normal reads but kept in the database.
- Fields: title, description, due date, done flag, project. Priority still to confirm.

### Projects
- Create, read, update and delete projects. A todo can belong to a project.
- Soft delete, same as todos. Still to decide what happens to a project's todos when it is deleted.

### Checklists
- Every todo can have a checklist: a list of items, each with text and a done flag.
- Add, edit, check, uncheck, reorder and delete items.

### Attachments (media)
- Attach files to a todo: images, videos, documents and other files.
- List, download and delete a todo's attachments.
- File contents are kept in file storage, not in SQLite. SQLite keeps only the details (name, type, size, owner).

### Sharing
- The owner can share a private todo with other users.
- The owner can see who a todo is shared with and stop sharing it.
- Shared todos show up for the people they are shared with.

### Finding todos
- **Filter:** by project, done state and due date range.
- **Sort:** by due date, created date and updated date.
- **Search:** on title and description.
- **Cursor pagination** on every list endpoint.

### Due-date reminders
- Send a reminder when a todo comes due.
- Built on a **notifier abstraction** (one interface, many channels), so new channels can be added later.
- M1 channels: **webhook** and **log**.
- Run through the job queue (see the job queue research spike).

### Caching and rate limiting (Valkey)
- Cache hot reads.
- Rate limit per user and per API key.

### Operations
- Health check (liveness) and readiness check (checks SQLite and Valkey).
- Structured logs with request IDs.
- Distributed tracing with spans.
- Lightweight metrics. Research alternatives to Prometheus.

## Later

- **Recurring todos**, daily and weekly. Good to have, not in M1.

## Notes (not planned yet)

- Idempotency keys on create.
- ETags and conditional requests.
- Bulk operations.

## Still to decide

- Priority field on todos: yes or no?
- Tags, in addition to projects?
- Sharing: view only, or can people it is shared with also edit and mark it done?
- Sharing: can whole projects be shared too, or only single todos?
- Sharing: who can it be shared with? Any user, found by email?
- Sharing: does it belong in M1 or later?
- Checklists: can checklist items have their own due dates, or just text and done?
- Attachments: where are files stored? Local disk behind an interface (simple, M1), or S3-compatible storage such as MinIO (one more service to run)?
- Attachments: size limit per file, and which file types are allowed?
- Attachments: upload through the API, or through pre-signed upload links?
- Attachments: do we need image thumbnails or video previews (a job-queue task)?
- Checklists and attachments: in M1 or later?
- Deleting a project: soft delete its todos too, or detach them?
- Which reminder lead times: at the due time only, or configurable (for example, 1 hour before)?
