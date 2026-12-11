# User stories

Draft for review. Built from [features.md](features.md). Grouped by milestone, then by feature. Each story is small enough to become one or two vertical slices.

**Who's who**
- **User**: a registered person using the API.
- **Visitor**: someone without an account.
- **Integration**: a third-party client calling the API with an API key. It acts as the key's owner.
- **Collaborator**: a user something has been shared with.
- **Operator**: whoever runs and monitors the service.

**Rules that apply to every story**
- A user can never see another user's data unless it is shared with them. Asking for someone else's todo returns **404**, not 403, so the API does not reveal that it exists.
- Soft-deleted things act as if they don't exist: not in reads, lists, search or reminders.
- Every endpoint accepts a JWT or an API key, except sign-up, login and health checks.
- Errors use one shape (code, message, field details) across the API.

Assumptions are marked *(assumed)*. Confirm or correct them during review.

---

## M1 Core

### Accounts and access

**US-01 Sign up**
As a visitor, I want to sign up with my email and a password, so that I can keep my own todos.
- Email is unique, compared case-insensitively. A taken email returns 409.
- Password is at least 8 characters *(assumed)*. It is stored only as a hash.
- The response never contains the password or its hash.
- My reminder lead time starts at 15 minutes.

**US-02 Log in**
As a user, I want to log in with my email and password, so that I get a token for my requests.
- Correct details return a short-lived JWT access token, its expiry time, and a long-lived refresh token.
- A wrong email or wrong password both return the same 401 message.
- An expired or tampered access token returns 401.

**US-02a Stay logged in and log out**
As a user, I want to swap my refresh token for a new access token, and to log out, so that I stay signed in safely.
- Refreshing returns a new access token and a **new** refresh token. The old refresh token stops working (rotation).
- Using an old, already-rotated refresh token revokes that whole login session *(assumed: reuse detection)*.
- Logging out revokes the refresh token. Only a hash of each refresh token is stored.

**US-03 Manage API keys**
As a user, I want to create, list and revoke API keys, so that third-party tools can act for me.
- On creation, the full key is shown **once**. Only a hash is stored.
- The list shows each key's name, a short prefix, created date and last-used date, never the full key.
- A revoked key returns 401 straight away.
- An integration using my key sees exactly what I see.

**US-04 Set my reminder lead time**
As a user, I want to change how long before the due time I get reminders, so that reminders suit me.
- The default is 15 minutes.
- Changing it reschedules my pending reminders.

### Todos

**US-05 Create a todo**
As a user, I want to create a todo, so that I can track something I need to do.
- Title is required. Description, due date, priority, project and tags are optional.
- Priority is low, medium or high. Default is medium *(assumed)*.
- The project and tags must be mine. Otherwise the request fails with 422.
- A due date schedules a reminder (see US-19).

**US-06 View a todo**
As a user, I want to view one of my todos, so that I can see its details.
- Returns all fields, including tags and project.
- Someone else's todo, or a deleted one, returns 404.

**US-07 Update a todo**
As a user, I want to change a todo's title, description, due date, priority, project or tags, so that it stays correct.
- Only the fields I send change.
- Changing the due date reschedules its reminder.

**US-08 Mark a todo done or not done**
As a user, I want to mark a todo done, or undo that, so that I can track progress.
- Marking it done cancels its pending reminder.
- Marking it not done reschedules the reminder if the due date is still ahead.

**US-09 Delete a todo**
As a user, I want to delete a todo, so that it stops cluttering my list.
- The todo is soft-deleted: gone from reads, lists and search, but kept in the database.
- Its pending reminder is cancelled.
- Deleting it again returns 404.

### Projects

**US-10 Manage projects**
As a user, I want to create, rename and list my projects, so that I can group my todos.
- Project names are unique per user *(assumed)*.
- The list uses cursor paging.

**US-11 Delete a project**
As a user, I want to delete a project, so that I can drop work I no longer need.
- The project and **all its todos** are soft-deleted together, in one transaction.
- Reminders for those todos are cancelled.

**US-12 Move a todo between projects**
As a user, I want to move a todo into another project, or out of any project, so that I can reorganise.
- The target project must be mine.

### Tags

**US-13 Manage tags**
As a user, I want to create, rename, list and delete tags, so that I can label todos my own way.
- Tag names are unique per user, compared case-insensitively *(assumed)*.
- Deleting a tag removes it from every todo. The todos stay.

**US-14 Tag a todo**
As a user, I want to add and remove tags on a todo, so that I can find related work.
- A todo can have any number of tags.

### Finding todos

**US-15 Filter todos**
As a user, I want to filter my todos by project, tag, priority, done state and due date range, so that I see only what matters now.
- Filters can be combined. All of them must match.

**US-16 Sort todos**
As a user, I want to sort my todos by due date, priority, created date or updated date, ascending or descending, so that the most useful ones come first.
- Todos without a due date sort last *(assumed)*.

**US-17 Search todos**
As a user, I want to search my todos by words in the title and description, so that I can find one fast.
- Search can be combined with filters and sorting.

**US-18 Page through results**
As a user or integration, I want lists to come in pages with a cursor, so that large lists stay fast.
- The default page size is 20 and the maximum is 100 *(assumed)*.
- Each page returns a cursor for the next page. The last page returns none.
- Adding or deleting todos between pages does not repeat or skip items.
- A tampered or invalid cursor returns 400.

### Due-date reminders

**US-19 Get a reminder before a todo is due**
As a user, I want a reminder before a todo is due, so that I don't miss it.
- The reminder fires at the due time minus my lead time.
- If that time has already passed but the todo isn't due yet, it fires straight away *(assumed)*. If the todo is already past due, no reminder is sent.
- Every reminder is written to the log channel.
- A reminder is sent at most once per due date, even after retries *(assumed: duplicate deliveries are filtered by an ID)*.

**US-20 Receive reminders by webhook**
As a user or integration, I want to register a webhook URL for reminders, so that my own systems get them.
- I can set, change and remove my webhook URL. Only HTTPS URLs are accepted *(assumed)*.
- Each webhook call is signed so I can check it came from us *(assumed: HMAC signature header)*.
- A failed delivery is retried with backoff, then given up and logged.
- New channels can be added later without changing todo code. This is the notifier abstraction.

### Caching and rate limiting

**US-21 Fast reads**
As a user, I want repeated reads to be fast, so that the app feels instant.
- Hot reads are served from Valkey.
- After I change something, my next read shows the change. The cache is never stale for the writer.
- If Valkey is down, reads still work from Postgres, just more slowly.

**US-22 Rate limits**
As an operator, I want requests limited per user and per API key, so that one client can't overload the service.
- Going over the limit returns 429 with a Retry-After header.
- Every response carries headers showing the limit and what is left *(assumed)*.
- If Valkey is down, requests are let through and an error is logged *(assumed: fail open)*.

### Operations

**US-23 Health and readiness checks**
As an operator, I want liveness and readiness endpoints, so that the platform knows when to restart or route traffic.
- Liveness returns 200 while the process is up.
- Each service has its own readiness check. It returns 200 only when the service's Postgres database and the other dependencies it uses respond (Valkey; SeaweedFS for the media service from M3 onwards). Otherwise it returns 503 and names the failing check.
- Neither needs authentication.

**US-24 Structured logs with request IDs**
As an operator, I want one structured log line per request, tied together by a request ID, so that I can follow a request.
- Each request gets an ID, or keeps the one the client sent. The ID is returned in a response header.
- Logs are JSON. Passwords, tokens and keys are never logged.

**US-25 Tracing**
As an operator, I want spans for each request across transport, service, storage, cache and jobs, so that I can see where time goes.
- A reminder job's spans link back to the request that scheduled it.

**US-26 Metrics**
As an operator, I want lightweight metrics, so that I can watch traffic, errors, latency and the job queue.
- Request count, error count and latency per endpoint.
- Job queue depth, failures and retries.

---

## M2 Collaboration

### Checklists

**US-27 Manage checklist items**
As a user, I want to add, edit and delete checklist items on a todo, so that I can break it into steps.
- An item has text and a done flag, nothing else.

**US-28 Check off items**
As a user, I want to check and uncheck checklist items, so that I can track the steps.
- Checking every item does not mark the todo done *(assumed)*.

**US-29 Reorder items**
As a user, I want to reorder checklist items, so that they follow the order I work in.
- The new order is kept across reads.

### Sharing

**US-30 Invite someone to a project**
As a project owner, I want to invite a registered user to my project as a viewer or an editor, so that we can work on it together.
- I invite by email. The email must belong to a registered user. An unknown email returns 404.
- Access starts only when they accept.
- Inviting the same person twice updates the pending invite instead of making a new one.

**US-31 Invite someone to a single todo**
As a todo owner, I want to invite a registered user to a todo that isn't in any project, so that we can share just that one.
- A todo inside a project can't be shared on its own. Trying returns 409.
- If I later move a shared todo into a project, the people it was already shared with keep their access and roles. No new single-todo invites can be sent while it is in the project.

**US-32 Answer invites**
As a user, I want to see my pending invites and accept or decline them, so that I choose what I join.

**US-33 See what's shared with me**
As a collaborator, I want todos and projects shared with me to show up in my lists, so that I can work on them.
- Lists can be filtered to "mine", "shared with me" or both.
- Filter, sort, search and paging work the same for shared items.

**US-34 Manage who has access**
As an owner, I want to see who has access, change their role and remove them, so that I stay in control.
- Removing someone takes effect on their very next request, cache included.

**US-35 What collaborators can do**
As an owner, I want viewers to only read, and editors to also change things, so that my data stays safe.
- **Viewers** can read todos, checklists and attachments.
- **Editors** can also update todos, mark them done, manage checklist items and, from M3, manage attachments.
- Only the **owner** can delete, share, or move a todo in or out of a project *(assumed)*.

**US-35a Reminders for collaborators**
As an editor, I want reminders for todos shared with me, so that I don't miss shared work.
- Reminders go to the **owner and every editor**, not to viewers.
- Each person gets it at their own lead time, through their own channels *(assumed)*.
- This still holds after the todo is moved into a project.

---

## M3 Media

**US-36 Upload an attachment**
As a user, I want to attach an image, video, audio file or document to a todo, so that everything I need is in one place.
- I ask for an upload link, giving the file name, type and size. The API returns a short-lived pre-signed SeaweedFS link.
- Disallowed file types are refused when I ask for the link.
- A todo with 10 files, or a file that would take it over 100 MB in total, is refused (422).
- After uploading, I confirm. The API checks the real file in SeaweedFS. If its size or type breaks the rules, it is deleted and the attachment is refused.

**US-37 List and download attachments**
As a user, I want to list a todo's attachments and download them, so that I can use them.
- Each attachment shows its name, type, size, thumbnail state and a short-lived download link.

**US-38 Delete an attachment**
As a user, I want to delete an attachment, so that it no longer takes space or counts against the limit.
- The file and its thumbnail are removed from SeaweedFS, in the background.

**US-39 Thumbnails**
As a user, I want thumbnails for images and videos, so that I can see what a file is without downloading it.
- They are made in the background after the upload is confirmed.
- Thumbnail state is pending, ready or failed. A failure never blocks the attachment itself.

---

## M4 Recurring

**US-40 Recurring todos**
As a user, I want a todo to repeat daily or weekly, so that routine work is created for me.
- When I mark a recurring todo done, the next one is created with the next due date *(assumed)*.
- Stopping the repeat keeps the current todo.

---

## Review decisions

- Login gives an access token plus a refresh token.
- Invites give access only after they are accepted. Telling the caller that an email has no account is acceptable.
- Reminders for shared todos go to the owner and editors, including after the todo is moved into a project.
- Allowed media includes audio, as well as images and videos.
