---
name: code-review
description: Review FilmXFund code changes (Go backend or Next.js frontend) for correctness, separation of concerns, naming, extensibility and unit testability. Use when asked to review changes, a branch, a PR or specific files, and before calling your own non-trivial change done.
---

# FilmXFund code review

A review is only useful if every finding is **real, located and actionable**. Prefer five verified
findings over twenty guesses.

## 1. Process

1. **Scope.** `git status`, `git diff --cached`, `git diff`, and untracked files. Know exactly what
   changed; review the diff, but read the whole surrounding file and its callers.
2. **Run the checks.**
   - Backend (`backend/`): `go build ./... && go vet ./... && go test ./... && gofmt -l .`
   - Frontend (`frontend/`): `pnpm check && pnpm build` (and the `frontend-conventions` skill).
3. **Walk the checklist** (section 2) for every changed file.
4. **Verify each finding** before reporting it: trace the call path, check the model/column, check
   whether it is routed or used. Drop anything you can't demonstrate.
5. **Report** (section 4). Do not change code unless asked; offer to.

## 2. Checklist

### Correctness (always first)
- Errors handled, never silently dropped (`x, err := …` followed by use of `x` without checking `err`).
- Nil dereferences, wrong column/field names, queries against columns that don't exist.
- Data actually persisted: models included in migrations; transactions cover all writes that must
  succeed together.
- HTTP semantics: 201 for create, 400 malformed body, 401 unauthenticated, 403 wrong role/portal,
  404 missing, 409 conflict/duplicate, 422 invalid input. Error messages match the operation.
- Unique-constraint violations mapped to a domain error (409), not leaked as 500.

### Separation of concerns
| Layer | Owns | Must not |
| --- | --- | --- |
| **Router / middleware** (`cmd/api/main.go`, `middleware/`) | Routes, authentication, portal authorization | Business rules |
| **Controller** (`controller/`) | Bind & validate request shape, read session, call one service method, map domain errors → HTTP | Talk to the DB, contain business rules, check portal type (middleware does) |
| **Service** (`service/`) | Business rules, validation/normalisation, orchestration, transaction boundaries (via an abstraction) | Know about HTTP/gin, depend on `*gorm.DB` directly |
| **Repository** (`repository/`) | Persistence for **one** aggregate, DB → domain error mapping | Business rules, writing another aggregate's table |
| **Model / DTO** | Shape of data | Behaviour beyond simple helpers |

- One responsibility per function. A create that also normalises, validates and persists two
  tables should delegate each step.
- The same rule is implemented once (e.g. video detail validation shared by create and update).

### Naming
- Go: `MixedCaps`; acronyms upper-case (`OTP`, `URL`, `ID`); local variables lower-case;
  one receiver name per type, short and consistent (`r` repository, `s` service, `c`/`ctrl`
  controller — pick the one the package already uses).
- Names say what, not how: `PublishVideo`, not `Update2`; `creatorUserID`, not `cid`.
- Errors: `Err<Thing><Problem>` sentinels in `common-pkg/errors`; used where they belong (no
  `ErrInvestorNotFound` returned for a video lookup).
- Files/packages: no package names that shadow the standard library (`context`, `errors` as a
  package you then must alias everywhere is a smell — prefer `appctx`, `apperrors`).
- Frontend: see `frontend-conventions` §1.

### Extensibility
- New variants via data, not edits everywhere: typed enums with a list of valid values
  (for example a list of video content types), maps from enum → behaviour.
- Portal-specific behaviour behind an interface (`PortalAccount`) rather than `if userType == …`.
- Schema ready for the known next step (e.g. video visibility as a typed field so paid access levels
  can be added later without a migration rewrite).
- No dead scaffolding: empty files, unused services, unused errors — add them with their first use.

### Unit testability
- Services depend on **small interfaces defined in the consumer package**, not concrete repositories
  or `*gorm.DB`. Constructors take those interfaces.
- Transactions go through a `TransactionRunner` (or unit-of-work) interface so services can be
  tested with fakes.
- Pure logic (normalisation, validation, state transitions) lives in pure functions with no I/O.
- Time, IDs and randomness are injectable when they affect behaviour under test.
- New behaviour comes with tests: table-driven for pure functions, fakes for services, miniredis
  for Redis, httptest for controllers.

## 3. Severity

| Level | Meaning |
| --- | --- |
| **Blocker** | Crashes, data loss/corruption, security hole, or the feature cannot work at runtime |
| **Major** | Wrong behaviour in a realistic case, wrong API contract, design that blocks testing or extension |
| **Minor** | Naming, consistency, dead code, small duplication |

## 4. Report format

Start with a 2–3 line verdict (can it merge?). Then findings grouped by severity, each as:

- **`file.go:line` — short title.** What is wrong, the concrete failure ("POST without a session →
  nil pointer panic"), and the fix (a code sketch when the fix isn't obvious).

End with: checks run and their results, what you did not review, and an offer to apply the fixes.
Mention adjacent pre-existing problems separately, labelled as such.
