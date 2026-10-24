# FilmXFund — Web

The FilmXFund frontend: **two separate Next.js apps**, one per portal, plus a package they share.
Both talk to the Go API in `../backend`. See [ADR 0001](../docs/product/decisions/0001-separate-investor-and-partner-portals.md).

| Folder             | What it is                                                                | Dev URL               |
| ------------------ | ------------------------------------------------------------------------- | --------------------- |
| `investor_portal/` | Investor app: login, signup, dashboard, and (for now) the public pages    | http://localhost:3000 |
| `partner_portal/`  | Partner (filmmaker) app: login, dashboard                                 | http://localhost:3001 |
| `shared/`          | `@filmxfund/shared`: design system, styles, API client, login flow, utils | —                     |

It is one pnpm workspace: one install, one lockfile, one version of each dependency (the `catalog`
in `pnpm-workspace.yaml`), and the lint/format/test tooling at this folder's root.

## Stack

| Concern       | Choice                                                          |
| ------------- | --------------------------------------------------------------- |
| Framework     | Next.js 16 (App Router, Cache Components, Turbopack), React 19  |
| Language      | TypeScript (strict)                                             |
| Styling       | Tailwind CSS v4 — tokens and classes in `shared/src/styles/`    |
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
cp investor_portal/.env.example investor_portal/.env.local
cp partner_portal/.env.example partner_portal/.env.local
pnpm dev                     # both apps; run the Go API alongside
```

Locally the backend accepts OTP `123456` (`auth.use_default_otp` in `backend/config/local.yml`).

Portals and their ports are configured once in `portals.config.mjs`. Every task below runs for
all portals, or only the ones you name — e.g. `pnpm dev partner_portal`:

| Script                 | What it does                                                 |
| ---------------------- | ------------------------------------------------------------ |
| `pnpm dev [portal…]`   | Dev servers with hot reload                                  |
| `pnpm build [portal…]` | Production build, ready to run (static assets copied in)     |
| `pnpm start [portal…]` | Run the production builds (`pnpm build` first)               |
| `pnpm check`           | Lint + typecheck + unit tests, all packages (run before PRs) |
| `pnpm test:watch`      | Vitest in watch mode                                         |
| `pnpm format`          | Prettier                                                     |

Output from several portals is prefixed with the portal's name; Ctrl+C stops them all. The runner
is `scripts/portals.mjs`.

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

Mobile number + OTP. One flow for login and signup, shared by both apps (`LoginFlow` in
`shared/src/features/auth`); each app passes its portal:

1. `POST /api/{portal}/auth/otp/send` with the phone number
2. `POST /api/{portal}/auth/otp/verify` → sets the session cookie, returns `{ is_new_user }`
3. Then:
   - **Investor:** existing user → `?next=` or `/dashboard`; new number → `/signup` →
     `POST /api/investor/user`.
   - **Partner:** straight to `/dashboard`; the backend creates the organization and its `PENDING`
     KYC at first login, so there is no details step.

Route protection has two layers:

- Each app's `src/proxy.ts` (Next 16's name for middleware): **optimistic** — redirects to
  `/login?next=…` when that portal's cookie is missing (`redirectSignedOutVisitor`).
- `SessionGate` / `requireSession()`: **authoritative** — calls `/me` and redirects if the session is
  invalid or expired. The investor app's `InvestorSessionGate` also sends unfinished signups to
  `/signup`.

## Project structure

```
frontend/
├── package.json, pnpm-workspace.yaml   Workspace scripts and the dependency catalog
├── eslint.config.mjs, .prettierrc.json, vitest.config.mts, tsconfig.base.json
├── shared/src/                 @filmxfund/shared — used by both apps
│   ├── styles/                   All CSS — see "Styling" below
│   ├── components/ui/            Design-system primitives (Button, TextField, Badge…)
│   ├── components/layout/        AppRoot (fonts, providers), error/404/legal page bodies
│   ├── components/brand/         Logo
│   ├── features/auth/            Login flow, session helpers, route guard
│   ├── lib/                      API clients, env, formatting, hooks, cn()
│   ├── config/                   Routes every app has (/, /login, /dashboard, legal), site facts
│   ├── content/                  App-wide copy (404, error page)
│   └── providers/                Client context providers
├── shared/next-config.mjs      The Next.js config both apps use
├── investor_portal/src/
│   ├── app/                      (marketing) /, /films, legal · (auth) /login, /signup · /dashboard
│   ├── features/signup/          Investor signup (name), InvestorSessionGate
│   ├── config/portal.ts          PORTAL = "investor", investor-only routes
│   ├── content/portal-content.ts Investor-specific copy
│   └── proxy.ts
└── partner_portal/src/
    ├── app/                      (auth) /login · /dashboard · legal · / redirects to /dashboard
    ├── config/portal.ts          PORTAL = "partner"
    ├── content/portal-content.ts Partner-specific copy
    └── proxy.ts
```

Each app's own code is imported as `@/…`; shared code as `@filmxfund/shared/…` (inside `shared`
too, never `@/`).

**Where does new code go?** Used by one portal → that app's `src/features/<domain>`. Used by both →
`shared/src`. Don't import one app from the other.

## Styling

All styles live in `shared/src/styles/`; each app's `app/globals.css` only imports them. If a style appears on two screens, give it a class there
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
  `<Suspense>` (see `app/dashboard/layout.tsx`). Public pages prerender into a static shell.
- **No hex codes or one-off sizes in components.** Use the tokens and classes above. Gold is for
  primary actions and highlights only; status colours only carry meaning.
- **Money:** amounts are rupees; format with `formatINR` / `formatINRCompact` (`₹4.20 Cr`).
  Never present projections as results.
- **Paths:** import from `@filmxfund/shared/config/routes` or the app's `@/config/portal`
  rather than hard-coding URLs.
- Next.js 16 differs from older versions — check `node_modules/next/dist/docs/` (see `AGENTS.md`).

## Docker

One image per app, built from this folder:

```bash
docker build --build-arg APP=investor_portal --build-arg BACKEND_URL=http://api:8080 -t filmxfund-investor .
docker build --build-arg APP=partner_portal  --build-arg BACKEND_URL=http://api:8080 -t filmxfund-partner .
docker run -p 3000:3000 filmxfund-investor
```

`BACKEND_URL` is a build arg because rewrites are compiled into the build output.
