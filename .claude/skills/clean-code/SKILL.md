---
name: clean-code
description: Coding standards to follow whenever you WRITE or CHANGE code in this repo (backend Go or frontend Next.js/React/TypeScript), especially after a feature-design doc is approved. Enforces descriptive naming (no abbreviations/short names), small single-responsibility functions, grouping similar functions into reusable modules, and writing unit-testable code with tests for every case. For frontend, also enforces idempotency and navigation safety (back/forward, refresh, deep-link must not break the page). Use it as the implementation companion to the feature-design skill.
---

# Clean code — how to write code in this repo

Apply this whenever you implement or modify code. If the work came from a `feature-design` doc, the
doc's section 3 (functions) and section 6 (tests) are your checklist — build exactly that, to this bar.

## 1. Naming — full words, no cryptic short names

- Use complete, descriptive names: `creatorRepository` not `cr`, `remainingAttempts` not `rem`,
  `calculateExpiryTime` not `calcExp`, `isPhoneVerified` not `flag`. Spell domain terms out.
- Functions are verbs (`sendVerificationCode`, `findCreatorByHandle`); booleans read as questions
  (`isExpired`, `hasActiveSession`, `canEditProfile`); collections are plural (`sessions`, not `s`).
- Only the tiny, conventional locals are allowed short: loop `i`, `err` (Go), `ctx`, `ok`. Nothing else.
- Match existing names in the domain so the codebase reads consistently; don't invent a new word for an
  existing concept — read the domain's models/DTOs first.

## 2. Functions — small, one job, readable top-to-bottom

- One function does one thing. If you need "and" to describe it, split it.
- Prefer early returns / guard clauses over deep nesting. Handle errors and invalid input first.
- Keep functions short enough to read without scrolling; extract a well-named helper instead of a
  comment that explains a block.
- No hidden surprises: a function's effects should be obvious from its name and signature. Pass
  dependencies in (context, repo, clock) rather than reaching for globals — this is also what makes it
  unit-testable.
- Pure logic (validation, formatting, calculations, parsing) goes in pure functions with no I/O, so they
  test fast and in isolation.

## 3. Modules — group similar functions, make them reusable

Follow the existing layered layout; put each function where its peers already live:

**Backend (Go, `backend/internal/<domain>/`):**
- `models/` data structures · `dto/` request/response shapes · `repository/` data access only ·
  `service/` business logic · `controller/` HTTP in/out only · `middleware/` cross-cutting ·
  `utils/` generic reusable helpers · `appctx/` request context.
- Cross-domain reusable code goes in `internal/common-pkg/`. If you write the same logic twice, lift it
  into a shared function in `utils/` or `common-pkg/` and call it from both.
- Keep layers honest: controllers don't run SQL, repositories don't contain business rules.

**Frontend (`frontend/`, pnpm monorepo):**
- Truly shared code (UI primitives, hooks, API client, zod schemas, helpers) lives in the `shared`
  package and is imported by apps — not copy-pasted per portal.
- One component = one concern. Extract reusable logic into custom hooks (`useX`) and pure helpers; keep
  components declarative.
- This is **Next.js 16 (breaking changes vs. older Next)** — read the relevant guide under
  `node_modules/next/dist/docs/` before writing routing/server-component code; don't rely on old habits.

## 4. Tests — write them, cover every case

- Every service/util function gets unit tests alongside it: Go `<file>_test.go` (table-driven tests are
  the norm here — see existing `service/*_test.go`, `utils/phone_test.go`); frontend uses **vitest**
  (`*.test.ts(x)`), config at `frontend/vitest.config.mts`.
- Cover: happy path, every edge case named in the design (nil/empty, not found, duplicate, boundary,
  invalid input, permission denied), and **idempotency** (calling twice is safe / returns the same
  result). One test per response case for API-level logic.
- Tests must be deterministic: inject the clock / randomness / IDs rather than calling `time.Now()` or
  generating UUIDs inline, so results are reproducible.
- Run the suite before claiming done (`cd backend && go test ./...`; `cd frontend && pnpm test`) and
  report real output. If something fails or is skipped, say so.

## 5. Frontend-specific: idempotency and navigation safety

UI must survive the things users actually do. Build and test for:
- **Back/forward navigation:** going into a page/flow then pressing browser back (and forward again)
  must not break it, double-fire effects, or leave stale state. Clean up subscriptions/timers/aborts in
  effect cleanups; key data fetches by their inputs (react-query handles caching/dedup — use it).
- **Refresh / deep link:** state that matters (filters, step, selected id, pagination) lives in the URL
  so a refresh or shared link restores the same view; don't keep it only in volatile memory.
- **Idempotent actions:** disable the submit button and guard against double-submit while a mutation is
  in flight; a retried mutation must not create duplicates (coordinate with the backend's idempotency).
- **Every async view renders loading, empty, and error states** — never a blank or frozen screen.
- Forms: react-hook-form + zod for validation; show which field failed, matching the API's error shape.

## 6. Before you say it's done
- Code matches the approved design (functions, modules, API, responses).
- Names are descriptive; functions are small and single-purpose; shared logic is in a module, not duplicated.
- Tests exist for every case (incl. idempotency and, for UI, navigation) and pass — output reported.
- Lint/format clean (`pnpm lint` / `prettier`; `gofmt`/`go vet`).

---

# Added detail

## Naming quick-reference
| Instead of | Write | Why |
| --- | --- | --- |
| `cr`, `repo`, `svc` | `creatorRepository`, `authService` | role is obvious at the call site |
| `calcExp(t)` | `calculateExpiryTime(publishedAt)` | verb + what + meaningful param |
| `flag`, `ok2`, `tmp` | `isPhoneVerified`, `hasActiveSession` | booleans read as yes/no questions |
| `data`, `res`, `obj` | `storyViews`, `shareTarget` | name the thing, not its shape |
| `d`, `n` (non-trivial) | `remainingAttempts`, `duration` | only `i`/`err`/`ctx`/`ok` stay short |
| `GetData()` doing a write | `recordStoryView()` | name reveals the side effect |

## The patterns that make code testable (see `references/examples.md` for full code)
- **Inject dependencies** (repo, clock, id-generator, http client) through the constructor/params; never
  reach for globals or call `time.Now()` / `uuid.New()` inline. Tests pass fakes and assert exact values.
- **Keep a pure core.** Validation, formatting, calculation, mapping → pure functions with no I/O. Push
  I/O to the edges (repository, controller). Pure functions are the cheapest, most valuable tests.
- **Thin controllers, fat-free services.** Controller: parse → authorize → call service → map result to
  HTTP. Service: the rules. Repository: the query. A test of the rules shouldn't need HTTP or a DB.
- **Return typed errors**, map them to responses at the edge (`references/examples.md` shows the gin map).

## Table-driven tests (the repo norm)
Go tests are table-driven: a slice of `{name, input, want, wantErr}` cases looped with `t.Run`. One row
per edge case named in the design. Frontend: vitest `describe/it`, one `it` per case; render + user-event
for components; test hooks via `@testing-library/react`'s `renderHook`. Full examples in
`references/examples.md`.

## Commit-sized, reviewable changes
- Build in small vertical slices (model+repo+service+controller+tests for one capability) rather than a
  giant drop. Each slice should compile, pass tests, and be independently reviewable.
- Don't leave dead code, commented-out blocks, or TODOs without an owner. Delete instead of commenting.

## Expanded definition of done
- [ ] Matches the approved `feature-design` doc (functions, modules, API, responses) — note any deviation.
- [ ] Names are descriptive; no function does more than one job; shared logic lives in one module.
- [ ] Pure core is pure; dependencies injected; no inline clock/uuid/global in logic.
- [ ] Tests exist for **every** case in the design incl. idempotency and (UI) navigation; they're
      deterministic; the suite passes and you reported the real output.
- [ ] Typed errors mapped to the right status; validation matches the gin envelope.
- [ ] Lint/format clean (`pnpm lint`, prettier; `gofmt`, `go vet`).
- [ ] No secrets, keys, or the user's private data committed or logged.

## Implement to the design blocks (shared notation with feature-design)

The `feature-design` plan describes each module and function in line-by-line text blocks. Build directly
against them so code and design stay in lock-step:
- A **Structure block** (`class X: - field: type … + method(args) -> ret`) is the struct/class to create —
  field types and method signatures come straight from it (`+` exported, `-` unexported/private, `Type?`
  nullable/pointer).
- A **Core-logic block** is the function body: one line ≈ one step, in the same order, naming the same
  calls. If the real code needs to diverge from the block, update the design doc too (don't let them drift).
- An **Edge-case block** ("reject before touching state") becomes the **guard clauses at the top** of the
  function (early returns, typed errors) **and** one unit test per line.

When you add or change code without a prior design doc, sketch the same three blocks (structure / core
logic / edge cases) in the PR description or a comment before writing it — it is the cheapest way to get
the altitude right and makes review fast.
