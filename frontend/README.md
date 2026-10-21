# FilmXFund — Web

Next.js frontend for FilmXFund. Talks to the Go API in `../backend`.

## Stack

| Concern       | Choice                                                          |
| ------------- | --------------------------------------------------------------- |
| Framework     | Next.js 16 (App Router, Cache Components, Turbopack), React 19  |
| Language      | TypeScript (strict)                                             |
| Styling       | Tailwind CSS v4 — shared tokens and classes in `src/styles/`    |
| Fonts         | DM Serif Display (editorial) + Inter (UI, data) via `next/font` |
| Server state  | TanStack Query                                                  |
| Forms         | React Hook Form + Zod                                           |
| UI primitives | `class-variance-authority` variants, `lucide-react` icons       |
| Testing       | Vitest + Testing Library                                        |
| Quality       | ESLint, Prettier (+ Tailwind class sorting), GitHub Actions     |
| Deploy        | `output: "standalone"` + Dockerfile                             |

## Getting started

```bash
pnpm install
cp .env.example .env.local   # BACKEND_URL defaults to http://localhost:8080
pnpm dev                     # http://localhost:3000 — run the Go API alongside
```

Locally the backend accepts OTP `123456` (`auth.use_default_otp` in `backend/config/local.yml`).

| Script            | What it does                                   |
| ----------------- | ---------------------------------------------- |
| `pnpm dev`        | Dev server                                     |
| `pnpm build`      | Production build                               |
| `pnpm check`      | Lint + typecheck + unit tests (run before PRs) |
| `pnpm test:watch` | Vitest in watch mode                           |
| `pnpm format`     | Prettier                                       |

## How it talks to the backend

```
Browser ──/api/*──▶ Next.js (rewrite) ──▶ Go API :8080/api/*
Server Components ── serverFetch() ─────▶ Go API (forwards the request's cookies)
```

- The browser **never** calls the Go API directly. `/api/*` is rewritten in `next.config.ts`, so the
  backend's HttpOnly session cookie (`inv_session_id` / `ptr_session_id`) is first-party and no CORS
  is needed.
- Client code: `apiFetch()` in `src/lib/api/client.ts` (wrapped by TanStack Query hooks).
- Server code: `serverFetch()` in `src/lib/api/server.ts`.
- Errors are thrown as `ApiError { status, message }`, where `message` is the backend's `error` field.

## Auth

Phone number + OTP only. One flow for login and signup:

1. `POST /api/{portal}/auth/otp/send` with the phone number
2. `POST /api/{portal}/auth/otp/verify` → sets the session cookie, returns `{ is_new_user }`
3. Existing user → `?next=` or the dashboard. New user → `/signup` → `POST /api/investor/user`

Route protection has two layers:

- `src/proxy.ts` (Next 16's name for middleware): **optimistic** — redirects to `/login?next=…` when
  the portal's cookie is missing.
- `SessionGate` / `requireSession()` (`src/features/auth`): **authoritative** — calls `/me` and redirects
  if the session is invalid or expired.

## Project structure

```
src/
├── app/                      Routes only — keep pages thin
│   ├── (marketing)/          Public + SEO: landing, /films, /films/[slug]
│   ├── (auth)/               /login, /signup
│   ├── investor/             Authenticated investor portal
│   ├── partner/              Authenticated filmmaker portal
│   ├── layout.tsx            Fonts, metadata, providers
│   ├── error.tsx, not-found.tsx
├── styles/                   Shared styling — see "Styling" below
│   ├── globals.css             entry (imported once in app/layout.tsx)
│   ├── tokens.css              colors, fonts, radius, widths
│   ├── base.css                body, focus ring, selection
│   ├── typography.css          type-* classes (one per Figma text style)
│   ├── layout.css              page-container, section-y
│   └── components.css          btn, card, field, link
├── components/
│   ├── ui/                   Design-system primitives (Button, Input, Badge…) — no business logic
│   ├── layout/               Navigation, footers, shells
│   └── brand/                Logo
├── features/<domain>/        Everything for one domain, colocated:
│   ├── api.ts                  endpoint calls
│   ├── hooks.ts                TanStack Query hooks (client)
│   ├── schemas.ts              Zod schemas for forms/inputs
│   ├── types.ts                DTOs mirroring backend controller/*_dto.go
│   ├── constants.ts            domain rules (lengths, country code)
│   ├── content.ts              all user-facing copy for the feature
│   ├── errors.ts               ApiError -> user message
│   ├── session.ts / *.server   server-only helpers
│   └── components/             components specific to this domain
├── lib/                      Framework-agnostic helpers: api clients, env, formatting, hooks, cn()
├── content/                  App-wide copy (404, error page)
├── config/                   routes, site metadata
├── providers/                Client context providers
└── proxy.ts                  Edge route guard
```

Add new domains as `features/films`, `features/investments`, `features/proposals`, etc.

## Styling

All shared styles live in `src/styles/`. If a style appears on two screens, give it a class there
instead of repeating utilities in each component.

| Need         | Use                                                                                                                                                                                                                                           |
| ------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Colors       | `bg-canvas` `bg-surface` `bg-elevated` · `text-fg` `text-fg-muted` `text-fg-subtle` · `border-line` · `bg-gold` `text-gold` · `text-positive-fg` `text-danger-fg` · `bg-tint-gold`                                                            |
| Text styles  | `type-display-xl` `type-display-l` `type-h1` `type-h2` `type-h3` `type-h4` · `type-film-l` `type-film-m` · `type-body-l` `type-body` `type-body-s` · `type-label` `type-label-s` · `type-overline` · `type-data-xl` `type-data-l` `type-data` |
| Page padding | `page-container` (20 / 40 / 64px sides, max 1440px) · `section-y` (80 → 120px)                                                                                                                                                                |
| Widths       | `max-w-page` `max-w-reading` (720px) `max-w-form` (500px)                                                                                                                                                                                     |
| Buttons      | `btn` + `btn-primary` / `btn-secondary` / `btn-ghost` + optional `btn-lg` / `btn-sm`                                                                                                                                                          |
| Surfaces     | `card`                                                                                                                                                                                                                                        |
| Forms        | `field-label`, `field` (`aria-invalid` for errors), `field-hint`, `field-error`                                                                                                                                                               |
| Links        | `link`                                                                                                                                                                                                                                        |

```tsx
<section className="section-y">
  <div className="page-container">
    <p className="type-overline text-gold">Now raising</p>
    <h2 className="type-h1">Film opportunities</h2>
    <Link href={routes.films} className="btn btn-secondary">
      View all films
    </Link>
  </div>
</section>
```

- Type styles are responsive on their own (`type-h1` is 32px on mobile, 44px on desktop).
- Component classes are in Tailwind's `components` layer, so utilities override them:
  `btn btn-primary w-full`.
- React wrappers in `components/ui` (e.g. `<Button variant="secondary" size="lg">`) use these same
  classes — CSS is the single source of truth.
- Spacing uses Tailwind's default 4px scale, which matches Figma (`p-4` = 16px, `gap-6` = 24px).
- To change a brand value, edit `tokens.css` and the matching Figma variable together.

## Conventions

The full rulebook is the project skill at `.claude/skills/frontend-conventions/SKILL.md`
(Claude Code loads it automatically when working in `frontend/`). Highlights:

- **Server Components by default.** Add `"use client"` only for interactivity.
- **Cache Components is on.** Anything that reads cookies or the session must render inside
  `<Suspense>` (see `app/investor/layout.tsx`). Public pages prerender into a static shell.
- **No hex codes or one-off sizes in components.** Use the tokens and classes above. Gold is for
  primary actions and highlights only; status colours only carry meaning.
- **Money:** amounts are rupees; format with `formatINR` / `formatINRCompact` (`₹4.20 Cr`).
  Never present projections as results.
- **Paths:** import from `@/config/routes` rather than hard-coding URLs.
- Next.js 16 differs from older versions — check `node_modules/next/dist/docs/` (see `AGENTS.md`).

## Docker

```bash
docker build --build-arg BACKEND_URL=http://api:8080 -t filmxfund-web .
docker run -p 3000:3000 filmxfund-web
```

`BACKEND_URL` is a build arg because rewrites are compiled into the build output.
