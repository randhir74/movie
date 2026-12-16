---
name: feature-design
description: Explain the approach for a feature BEFORE writing any code, in a structured, interview-style breakdown (HelloInterview style). Use whenever the user gives a task, feature or change to build ("build X", "add Y", "implement Z", "I want a feature that..."). Produces a design doc at docs/design/<slug>.md AND a visual Claude artifact covering use case, table/data model, functions (invocation order, logic, edge cases), API structure, response examples for different payloads, and test/edge cases. Then STOP and wait for the user's approval. Only after approval, implement using the clean-code skill.
---

# Feature design — explain the approach before building

When the user hands you a task, do **not** jump to code. First design it out loud the way a strong
engineer walks an interviewer through a problem on hellointerview.com: start from the use case, reach
the data model, then the functions and their logic, then the API and responses, and finish with how
you would test it. Capture that in a design doc **and** a visual artifact, then **stop for approval**.

## Golden rules

1. **Design first, code never (yet).** This skill ends at "waiting for approval". Do not create or edit
   any file under `backend/` or `frontend/` while this skill is active. The only files you write are the
   design doc and (optionally) a scratch note.
2. **Two deliverables, always:** (a) a Markdown design doc in the repo, (b) a Claude artifact (web page)
   that presents the same design visually, with the API structure and example responses.
3. **Ground it in this codebase.** This is Filmera: Go backend (layered `internal/<domain>/`) + Next.js 16 /
   React 19 / TypeScript frontend (pnpm monorepo). Read the relevant `docs/product/` spec (see the
   `product-docs` skill) and the existing code for the domain before designing, so the design fits what
   already exists. Reuse existing tables, DTOs, services and components where they fit; call that out.
4. **Be explicit about trade-offs and assumptions.** State what you assumed, what you left out of scope,
   and any decision you would flag for the user. Never present a guess as a settled fact.
5. **End by asking for approval**, listing exactly what you'll build and that you'll follow `clean-code`.

## Step 1 — Understand and locate

Before writing the doc:
- Restate the task in one sentence to confirm understanding.
- Read the matching product spec in `docs/product/` and the existing code for the domain
  (`backend/internal/<domain>/`, relevant frontend route/package). Note what to reuse vs. add.
- Pick a short kebab-case `<slug>` for the feature.

## Step 2 — Write the design doc

Write `docs/design/<slug>.md` using `templates/design-doc.md` as the structure. Fill **every** section.
Create `docs/design/` if it does not exist. The sections, in order:

### 1. Use case
What problem this solves and for whom. 2–4 concrete user stories ("As a creator, I can…"). Then:
- **Functional requirements** — numbered, each one testable.
- **Non-functional requirements** — scale, latency, consistency, auth, idempotency expectations.
- **In scope / Out of scope** — an explicit list so the boundary is clear.

### 2. Table structure / data model
For each table (map to Go models in `backend/internal/<domain>/models/`):
- A column table: `column | type | constraints (PK/FK/unique/not-null/default) | notes`.
- Relationships (1:1, 1:N, N:M and the join table), and the indexes you would add and **why**
  (which query each index serves).
- Migrations needed. Call out any denormalization or soft-delete/`deleted_at` decisions.

### 3. Functions and modules
This is the heart of the explanation — do it like a walkthrough:
- **Call flow:** name the entry point (the function invoked *first* for this feature — usually the
  controller handler) and trace the call order down through service → repository. A short ordered list
  or a tiny text sequence diagram (Request → Controller.X → Service.Y → Repository.Z → DB).
- **Per function**, in call order, give a sub-section with:
  - **Signature** — descriptive name, inputs, return/outputs, errors it can return.
  - **Responsibility** — one sentence; one job each.
  - **Logic** — numbered step-by-step pseudocode of what it does.
  - **Edge cases** — what can go wrong here and how it is handled (nil/empty, not found, duplicate,
    concurrent call, partial failure, permission denied).
- **Module organization** — which file each function lives in, following the layered layout, and which
  pieces are generic enough to live in a shared/`utils` module and be reused + unit-tested elsewhere.

### 4. API structure
For each endpoint: `METHOD /path`, auth requirement, path/query params, request body schema (fields,
types, required?, validation rules), success status code, and which function handles it.

### 5. Response examples for different payloads
Concrete JSON for each realistic case, not just the happy path. At minimum:
- **Success** (200/201) with a filled example body.
- **Validation error** (400/422) — show the error shape and which field failed.
- **Unauthorized / forbidden** (401/403).
- **Not found** (404).
- **Conflict / idempotent replay** (409 or a 200 that safely returns the existing resource) — show what
  happens when the same request is sent twice.
Use the project's actual error/response envelope (read an existing controller to match it exactly).

### 6. Test cases and edge cases
List the tests you will write (these become real tests during implementation):
- **Unit tests** — per service/util function: happy path + each edge case named in section 3. Name them
  like the Go `_test.go` / vitest tests you'll create.
- **Integration / API tests** — one per response case in section 5.
- **Idempotency** — sending the same request twice produces one effect / a safe response.
- **Edge cases** — empty input, max length, boundary values, missing optional fields, invalid IDs,
  concurrent writes, pagination limits.
- **Frontend (if the feature has UI)** — also cover: navigating into the page then pressing **back** and
  forward must not break it or leave stale state; refresh/deep-link restores state from the URL;
  double-submit is prevented; loading and error states render. (The `clean-code` skill enforces these in
  code.)

## Step 3 — Build the artifact

Publish a Claude artifact (a self-contained HTML page) that presents the same design visually, so the
user can review it like a mini design review. Before the first publish of the session, read the
artifacts `guide` (pages topic), as its instructions require. The artifact should include:
- The use case + requirements as readable sections.
- The data model as rendered tables; a simple boxes-and-arrows call-flow diagram.
- The API table.
- **Example request/response payloads shown side by side** for each case in section 5 (tabs or stacked
  cards, syntax-styled JSON) — this is the part that is much nicer to read as a page than as Markdown.
- The test-case checklist.
Keep it clean and skimmable (see the `frontend-design` guidance). Give the user the artifact link.

## Step 4 — Stop and ask for approval

End your turn with a short message that:
- Links the design doc and the artifact.
- Lists, in a few bullets, exactly what you will create/change when approved.
- States that on approval you will implement it following the **`clean-code`** skill (proper naming,
  modular reusable + unit-testable functions, tests for every case above).
- Asks the user to approve or request changes. **Do not start building until they approve.**

---

# Added detail

## Where this sits in the skill pipeline
`brainstorm` (what could we build) → `product-critique` (is this the right bet) → **`feature-design`**
(how we'll build it) → `ui-design` (screens, if UI) → `clean-code` (implementation). If the task arrives
without a clear, validated problem, say so and suggest the upstream skill rather than designing on sand.

## Scale the design to the feature (don't over-document)
- **Small change** (one endpoint, a field, a bugfix-shaped feature): a lightweight doc is fine — sections
  1, 3, 5, 6 only, no artifact unless the user wants one. Still get approval.
- **Medium feature:** the full template, artifact optional.
- **Large/new domain** (like Stories): full template **and** the artifact, and flag a thin-slice option
  so the user can approve an MVP cut rather than the whole thing.
Say which size you picked and why in one line.

## Definition of ready (before you write the doc)
You should be able to answer, or you must ask:
- Who is the user and what triggers this feature? What's the success signal?
- Does a product spec exist (`docs/product/`)? Does code for this domain already exist to reuse?
- Any hard constraints (auth, scale, deadline, platform)?
If two or more of these are unknown and materially change the design, **ask** (one batched set of
questions) before designing — don't guess on load-bearing decisions. Small, reversible assumptions you
may make, but state them in the doc's "assumptions".

## Cross-cutting concerns to cover in every design
Fold these into the relevant sections so they aren't forgotten — see `references/conventions.md` for the
repo's concrete conventions:
- **AuthZ per endpoint** — who may call it (signed-in, owner, creator, admin), enforced where.
- **Validation** — every input's rule and the error it produces (match the gin `{ "error": … }` envelope).
- **Idempotency** — any state-changing call that could be retried needs a defined safe-replay behaviour.
- **Pagination & limits** — list endpoints state page size, cursor/offset, and max.
- **Migrations & backfill** — new columns/tables: default values, nullability, and how existing rows are
  handled. Note anything that needs a backfill step.
- **Failure & partial state** — what happens if a downstream (media processing, external call) fails
  mid-way; what the user sees.
- **Observability** — what to log/count for this feature so we can tell if it works (ties to the metric
  `product-critique` would ask for).
- **Privacy/trust & safety** — for UGC/social features: reporting, moderation hooks, abuse limits.

## Writing the "Functions" section well (the interview core)
- Always name the **first function invoked** explicitly and trace the call order — this is what the user
  asked for and what distinguishes this from a vague design.
- For each function give signature → one-sentence responsibility → numbered logic → edge cases. If a
  function needs more than ~7 logic steps, it's doing too much; split it (and say so).
- Call out which pieces are **pure and unit-testable** vs. which touch I/O — the clean-code skill will
  hold you to testing the pure core.
- Name the **reusable module** any shared logic belongs in, so implementation doesn't duplicate it.

## Worked mini-example (shape, not full depth)
> Task: "let a viewer save a video". Use case: a signed-in viewer bookmarks a published video to find it
> later (one story, FR: save/unsave is idempotent, only published videos). Data: a `save (user_id,
> video_id, created_at)` table, unique `(user_id, video_id)`. Functions: `SaveController.Save` (entry) →
> `SaveService.Save` (validate video is published → `SaveRepository.Insert … ON CONFLICT DO NOTHING`).
> API: `POST /api/videos/{id}/saves` 201, `DELETE …` 204. Responses: 201, 404 (not published), 401,
> idempotent replay → 201 no duplicate. Tests: save twice → one row; save unpublished → 404; unsave
> absent → 204.
This is the altitude every design hits before approval.

## Handling the approval gate
- If the user approves with changes, update the doc + artifact to match before coding — the doc is the
  contract for `clean-code`.
- If they approve a **thin slice**, record in §7 exactly what's in the slice and what's deferred, so
  scope is unambiguous.

## Representation format — write structures and logic as line-by-line text (REQUIRED)

Present the data model and the functions the way a strong candidate writes them on a whiteboard:
compact, line-by-line, language-agnostic text — not prose, and not only a markdown table. Use three
block types, each in its own clearly-labelled section. This is the part the reader reads first.

**1. Structure block** — for each table/entity AND each module ("class": Service, Repository, Board…).
Fields first, then operations. `-` = private/internal, `+` = public/exported. Every field has a type;
every operation shows its params, return type, and a short `// comment` where useful. `Type?` = nullable.

```
class Board:
    - rows: int = 6
    - cols: int = 7
    - grid: DiscColor?[rows][cols]

    + Board()
    + canPlace(column) -> bool
    + placeDisc(column, color) -> int      // returns row where disc lands
    + checkWin(row, column, color) -> bool
    + isFull() -> bool
```
Map to the repo: a Go struct + its methods, or a TS class/module; `+`/`-` ≈ exported/unexported
(capitalised vs lower-case in Go). Keep the markdown column table too (section 2) for DB
column types/constraints/indexes — but lead with this block.

**2. Core logic block** — one per non-trivial function, in call order, starting at the entry function.
One action per line, plain language, naming the real calls. No deep nesting; mirrors the real code.

```
Core logic (handleMove):
    Place the disc via board.placeDisc(column, player.getColor()) -> returns row
    Check for win via board.checkWin(row, column, player.getColor())
    If no win, check for draw via board.isFull()
    Switch turn if game is still in progress
    Return true
```

**3. Edge-case block** — per function, the rejections checked BEFORE any state change.

```
Edge cases (reject before touching state):
    Game is already over (state is WON or DRAW)
    Wrong player's turn
    Invalid column or column is full (delegated to Board)
```

Rules: lead section 2 (data model) with a Structure block per entity; lead section 3 (functions) with a
Structure block per module, then a Core-logic block + an Edge-cases block per function, in call order.
Prose only connects the blocks; the blocks carry the design.
