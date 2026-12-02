---
name: frontend-conventions
description: FilmXFund frontend coding standards. Load before writing or reviewing any code in frontend/ — new screens, components, styles, forms, API calls or tests — and follow it for every change.
---

# FilmXFund frontend conventions

Next.js 16 (App Router, Cache Components) · React 19 · TypeScript strict · Tailwind v4 ·
TanStack Query · React Hook Form + Zod · Vitest. Next 16 differs from older versions: check
`node_modules/next/dist/docs/` before using an API you are unsure of (see `AGENTS.md`).

## 1. Naming — readable over short

- Full words only. `phoneNumber`, not `ph`/`num`; `event`, not `e`; `error`, not `err`;
  `response`, not `res`; `index`, not `i` (except a trivial `.map((film, index) => …)`).
- Booleans read as questions: `isPending`, `hasError`, `canResend`, `shouldAutoFocus`.
- Handlers: `handleX` inside a component, `onX` for props (`onSubmit`, `onPhoneChange`).
- Components: PascalCase nouns (`PhoneField`). Hooks: `useX` (`useCountdown`).
- Files: kebab-case (`phone-field.tsx`), one exported component per file.
- Constants: `SCREAMING_SNAKE_CASE` for true constants (`OTP_LENGTH`); camelCase for config objects.

## 2. No hard-coding

| Kind of value                 | Where it lives                                                                     |
| ----------------------------- | ---------------------------------------------------------------------------------- |
| Colors, fonts, radius, widths | `shared/src/styles/tokens.css` (Tailwind tokens)                                   |
| Repeated visual patterns      | `shared/src/styles/components.css` / `typography.css` / `layout.css`               |
| URLs and paths                | `shared/src/config/routes.ts` (every app) · `<app>/src/config/portal.ts` (one app) |
| Site-wide facts               | `shared/src/config/site.ts` (name, support email, legal links)                     |
| Domain rules (lengths, codes) | `features/<domain>/constants.ts`                                                   |
| User-facing copy              | `features/<domain>/content.ts` · `<app>/src/content/portal-content.ts`             |
| App-wide copy (404, errors)   | `shared/src/content/app-content.ts`                                                |
| Values the server decides     | Read them from the API response (expiry, cooldowns, limits)                        |

Never in components: hex colors, `text-[13px]`-style arbitrary values, magic numbers, raw path
strings, or sentences of UI copy. Never duplicate a server rule the API already returns (e.g. use
`expires_in` from the response, not a frontend copy of the OTP lifetime).

## 3. DRY — but only for real repetition

- Same markup twice → a component. Same class list twice → a class in `shared/src/styles/`.
- Same logic twice → a hook (`shared/src/lib/hooks` if generic, `features/<domain>/hooks.ts` if not)
  or a pure function in `shared/src/lib`.
- Derive, don't duplicate: validation limits come from `constants.ts`; schemas use them; UI
  copy that mentions a limit takes it as a parameter.
- Don't abstract a single use "just in case".

## 4. Where code goes

`frontend/` is a pnpm workspace: `investor_portal/` is the Next.js app (the base of the single
Filmera app, ADR 0008) and `shared/` (`@filmxfund/shared`) holds generic, reusable code. App
features → the app. Design system, API client and auth → `shared`.

```
<app>/src/app/          Routes only. Pages compose feature components; no business logic.
<app>/src/features/     Features only this portal has (e.g. investor_portal/src/features/signup).
<app>/src/config/portal.ts       PORTAL constant + app-only paths.
<app>/src/content/portal-content.ts  Copy that differs per portal.
shared/src/components/ui/      Design-system primitives (Button, TextField, Badge…). No API calls,
                               no domain knowledge, props in → markup out.
shared/src/components/layout/  App-wide chrome (AppRoot, error/404 bodies, shells).
shared/src/components/brand/   Logo and brand marks.
shared/src/features/<domain>/  api.ts · hooks.ts · schemas.ts · types.ts · constants.ts · content.ts ·
                               errors.ts · session.ts (server-only) · components/
shared/src/lib/                Framework-agnostic helpers: API clients, formatting, generic hooks.
shared/src/content/            App-wide copy that doesn't belong to one feature.
shared/src/styles/             All CSS.
```

Imports: the app's own code is `@/…`; shared code is `@filmxfund/shared/…` — also inside `shared`
itself, which must never use `@/` (that means the importing app). A `ui/` component must never
import from `features/`. Features may import `ui/` and `lib/`. Shared components that differ per
portal take the portal (or the differing copy) as props instead of branching on it.

## 5. Styling

- Use the shared classes before writing utilities: `type-*` for text, `page-container` /
  `section-y` for spacing, `btn btn-*`, `field*`, `card`, `notice-*`, `badge-*`, `link`.
- Tailwind utilities are for layout glue (flex, gap, grid, widths) and one-off positioning.
- A new visual pattern used in 2+ places → add a class to the right file in `shared/src/styles/`.
- React wrappers in `components/ui` apply those classes; CSS stays the single source of truth.
- Gold (`gold`) only for primary actions, focus and key highlights. Status colors only carry meaning.
- Use `cn()` from `@filmxfund/shared/lib/utils` to merge classes; never string-concatenate class names.

## 6. Components

- Server Components by default. `"use client"` only for state, effects, events or browser APIs,
  and as low in the tree as possible.
- Props are typed with an exported `interface XProps`. Extend native props
  (`ComponentProps<"input">`) for primitives and spread the rest onto the element.
- Keep components small: if a file passes ~150 lines or does two jobs, split it.
- No `any`. No non-null `!` unless the invariant is commented.

## 7. Data and API

- Browser: `apiFetch` via TanStack Query hooks in `features/<domain>/hooks.ts`.
  Server: `serverFetch` / `features/<domain>/session.ts`.
- Request/response types in `features/<domain>/types.ts` mirror the Go DTOs exactly
  (snake_case fields). Convert to UI shapes at the edge, not throughout the tree.
- Map `ApiError` to user messages in `features/<domain>/errors.ts`, by status and response
  fields — never by matching backend message text.
- Anything reading cookies, the session or search params renders inside `<Suspense>`
  (Cache Components). `new Date()`/`Math.random()` must not run during prerender — use a
  Client Component or `connection()`.

## 8. Forms

- React Hook Form + `zodResolver(schema)`. Schemas live in `features/<domain>/schemas.ts`.
- Error messages come from the schema (`content.ts` strings), shown via the field's error slot.
- Every input has a visible label; errors are linked with `aria-describedby` and `aria-invalid`.
- Disable the submit button and show progress while a mutation is pending.

## 9. Accessibility and UX

- Semantic elements first (`button`, `label`, `fieldset/legend`, `nav`). Icons that carry no
  meaning get `aria-hidden`; icon-only buttons get an `aria-label`.
- Errors explain how to fix the problem. Announce async errors with `role="alert"`.
- Never present projections as results; never invent regulatory or security claims in copy.
- Keyboard: everything reachable and operable; visible focus (global `:focus-visible`).

## 10. Tests

- Vitest + Testing Library, files next to the code: `thing.test.ts(x)`.
- Test pure logic (schemas, formatting, error mapping) and interactive primitives (keyboard,
  paste). Query by role/label, not by class names.

## Before you finish

Run in `frontend/`: `pnpm format && pnpm check && pnpm build`. All must pass. Then re-read the
diff against sections 1–3: no short names, no hard-coded values, no copy-pasted blocks.
