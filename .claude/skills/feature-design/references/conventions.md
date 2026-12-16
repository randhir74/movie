# Repo conventions to design against (Filmera)

Concrete conventions so designs match the codebase instead of inventing new shapes. Verify against the
code when in doubt — these reflect `backend/internal/user/` and the frontend as of this writing.

## Backend (Go, gin)
- **Layout per domain:** `internal/<domain>/{dto,models,repository,service,controller,middleware,utils,appctx}`.
  Controllers do HTTP only; services hold business rules; repositories do data access only.
- **Error envelope:** handlers respond `c.JSON(status, gin.H{"error": "message", ...extras})`. Extra
  fields are allowed (e.g. `attempts_remaining`, `resend_in`). Match this exactly in response examples.
- **Status codes in use:** 200 ok, 201 created, 204 no content, 400 bad query/parse, 401 unauthenticated,
  403 forbidden, 404 not found, 422 invalid input (`ErrInvalidInput`), 429 rate-limited (with
  `Retry-After`). Prefer 422 for validation failures, 400 for malformed/unparseable requests.
- **Typed errors:** business errors live in `internal/common-pkg/errors` (e.g. `ErrInvalidInput`,
  `ErrInvalidOTP`), inspected with `errors.Is/As`; controllers map them to status codes. Design new
  error cases as typed errors, not ad-hoc strings.
- **Current user / session:** read from `appctx`; protected routes go through the auth middleware; creator
  actions through the creator guard.
- **DTOs:** request binding + response shaping live in `dto/` with `ToXResponse` mappers — design the
  request and response DTOs explicitly.
- **Enums as constants:** reuse `config.Platform*` and similar; don't hardcode enum strings in multiple
  places.
- **Tests:** table-driven `_test.go` beside the code; inject clock/IDs for determinism.

## API shape
- Resource-oriented paths under `/api/…`; sub-resources as `/api/<parent>/{id}/<children>`.
- **Safe reads are GET with no side effects** (so navigation/back never mutates); state changes are
  POST/PUT/PATCH/DELETE.
- **Lists:** define page size + cursor/offset + a hard max; return a stable order.
- **Idempotent writes:** use DB unique constraints + `ON CONFLICT DO NOTHING`, or an idempotency key, and
  define the replay response.

## Frontend (Next.js 16 / React 19)
- pnpm monorepo: shared code in the `shared` package (UI in `components/ui`, layout/state components in
  `components/layout`, hooks in `lib/hooks`, API client in `lib/api`). Apps import from `shared`.
- Data fetching via `@tanstack/react-query` (caching/dedup/retry); forms via `react-hook-form` + `zod`
  (define the zod schema in the design); styling via Tailwind v4 bound to `tokens.css`.
- This Next.js has breaking changes — consult `node_modules/next/dist/docs/` for routing/server-component
  specifics before finalising a design that depends on them.

## Product docs
- Requirement IDs are `<AREA>-<NNN>`, permanent, owned by the `product-docs` skill. A design may propose
  IDs but product-docs assigns the real ones and the area prefix. Statuses: Live / In development /
  Planned / Proposed / Deprecated.
