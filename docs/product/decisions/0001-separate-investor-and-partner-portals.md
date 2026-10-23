# 0001 — Separate investor and partner portals

| | |
| --- | --- |
| **Status** | Accepted |
| **Date** | 2026-10-23 |
| **Deciders** | Product team |

## Context

FilmXFund serves two very different groups: investors who fund films, and partners (filmmakers and
production companies) who raise funds. Their data, goals, onboarding, verification and screens
have little in common. An earlier design let a single signup choose "invest" or "raise funds" in
one shared app.

## Decision

FilmXFund has **two portals**, each delivered as an **entirely separate web application**:

- **Investor portal** — for users in `investor_users`: discover partners' film proposals and invest.
- **Partner portal** — for users in `partner_users`: set up an organization and propose films.

Users never pick a role inside a form; the portal decides it. Both portals share one API and one
design system, but have separate accounts, OTPs, sessions (cookies) and endpoints
(`/api/investor/*`, `/api/partner/*`).

## Consequences

- **Clearer products.** Each app shows only what its users need, with its own navigation and copy.
- **Independent delivery.** Each app is built, deployed and scaled on its own.
- **Stronger separation.** A session from one portal is rejected by the other's endpoints.
- **Two accounts for dual-role people.** Someone who both invests and makes films signs up on each
  portal separately (same phone number allowed) and can be logged in to both at once.
- **Shared code needs a home.** The design system and API client must be shared between the two
  apps (for example a monorepo with shared packages) rather than copied.
- **Migration.** The current `frontend/` is a single Next.js app containing both portals' routes; it
  will be split into an investor app and a partner app.
- **Superseded design.** The "How will you use FilmXFund?" choice at signup is removed.
