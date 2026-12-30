# Study tools and optional AI features

Mathua's free learning loop stays complete: curriculum, lessons, diagnostic,
practice, mastery, XP, streaks, review scheduling and history need no plan or
AI provider. This guide covers the optional study tools built around that loop.

These tools are available through the Mathua API and TypeScript client. Dedicated
learner screens are still being added, so the endpoints below are the source of
truth for current behavior.

## Durable AI turns

Long-running AI work uses durable turns instead of holding one request open.

- `POST /api/ai/turns` creates a turn for a capability such as
  `document_assistant`. An idempotency key makes retries return the same turn.
- `GET /api/ai/turns` lists your turns and `GET /api/ai/turns/{id}` returns
  status.
- `GET /api/ai/turns/{id}/events?after=` replays public events from a cursor.
  Event kinds include `turn_started`, `thinking`, `content`, `tool_call`,
  `tool_result`, `sources`, `result`, `error`, `user_reply` and `turn_finished`.
- `POST /api/ai/turns/{id}/cancel` requests cancellation.
- `GET /api/ai/turns/{id}/history` returns the allowlisted public projection of
  private model history.

Turns are owner-scoped and fail closed behind authentication, plan checks and
the runtime pause switch. A duplicate submission does not call a model twice.
Cancellation, lease loss and worker interruption are recorded explicitly. The
final answer event is separate from the terminal `turn_finished` event.

Private model requests, responses, provider replay fields and tool arguments stay
in private history tables. Public events never include hidden reasoning,
credentials, sensitive arguments or private provider fields.

## Agent-Skills playbooks

Playbooks are read-only reference text imported from a `SKILL.md` file or a
small ZIP archive through `/api/playbooks`.

- Accepted files must contain `SKILL.md` with a name and description.
- The importer strips always-on and auto-activation flags into provenance instead
  of activating the playbook automatically.
- Archives with path traversal, symlinks, executable entries, unsupported file
  types, oversized contents or excessive compression ratios are rejected.
- References are limited to Markdown and text files, with bounded archive size,
  file count and decompressed size.
- Imported playbooks record their source filename, checksum, frontmatter and
  provenance.
- Playbooks never execute code, never grant permissions and never become system
  policy.
- Deleting an account removes stored playbooks and imports are owner-scoped.

## Persistent AI memory

Persistent AI memory is off until you enable it with
`PUT /api/memory/preferences`.

- `GET /api/memory` returns the opt-in state and active memories.
- `POST /api/memory` stores a preference, goal, background note or note.
- `PATCH /api/memory/{id}` updates content or sensitivity while keeping the
  entry identity.
- `DELETE /api/memory/{id}` forgets the entry, clears its content and hides it.
  Add `?purge=1` to hard-delete the row and its revisions.
- `POST /api/memory/consolidate` deterministically merges duplicate content.
- `GET /api/memory/context` returns context only when memory is enabled and your
  configured provider or BYOK chain permits identified data.

Memory rejects secret-like content and answer-key material. Each change writes a
revision, and forgetting scrubs stored revision content. Memory is never read or
written by mastery, grading or review. Account deletion removes preferences,
entries and revisions.

## Interactive HTML learning pages

Interactive pages store learner-authored HTML through `/api/pages` and render it
through `/api/pages/{id}/view`.

- HTML is validated before storage. External URLs, external scripts, forms,
  cookies, network APIs, storage APIs and parent or top-window access are
  rejected. Inline SVG is allowed.
- Pages render in an iframe with `sandbox="allow-scripts"` and never
  `allow-same-origin`. Inner and outer content security policies block
  connections, frames, forms and base URL changes.
- Pages are owner-scoped and versioned. Updates and deletes require your
  account, and account deletion removes stored pages.
- The HTML size limit is 512 KiB per page.

Fetch the rendered document through the authenticated API client instead of
placing the protected view URL directly in an iframe `src` attribute.

## Study exports and privacy export

Mathua separates raw privacy access from formatted study reports.

- `GET /api/me/export` is always free. It returns your raw profile, courses,
  progress and attempts without credentials, tokens or private model history.
- `/api/exports` is a Mathua Plus capability under the existing `export`
  entitlement and the daily export limit. Request a formatted `study_report`
  JSON or `transcript_csv` CSV export. Creation runs as a durable job.
- `GET /api/exports/{id}` shows status and `GET /api/exports/{id}/download`
  returns an owner-only authenticated attachment. Exports expire after 24
  hours, and expiry clears the stored payload.
- `DELETE /api/exports/{id}` removes an export, including after a plan
  downgrade.

Formatted exports omit credentials, access tokens, private model history and
answer keys.

## What is free and what is Plus

- Free: core learning, durable turn APIs, playbooks, persistent AI memory,
  interactive learning pages and the raw privacy export.
- Mathua Plus: Course Mapper, Reasoning Lab, Readiness and Retention, cited
  Document Q&A, integrations, formatted study reports and CSV exports when the
  export capability is granted.
- Not offered: DeepTutor-style daily wrong-question queues, overdue counters,
  reminder notifications or permanent wrong-question debt. Mathua keeps review
  as FSRS-6 concept review, a two-miss remedial queue and a passive `/history`
  mistake log.

## Privacy and retention

Every new feature is owner-scoped and returns 404 across accounts. Account
deletion removes all new tables through foreign-key cascades and explicit
deletion steps. The server janitor sweeps expired export payloads and expired
import previews. Private model history is never included in public turn events,
exports or privacy downloads. See `docs/mathua-plus-privacy-retention.md` for
the complete data table and retention proposal.
