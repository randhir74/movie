# System overview

**Status:** Current · **Last reviewed:** 2026-10-23

How the product is put together, at the level product and engineering both need.

## 1. Shape of the system

```
 ┌──────────────────────┐        ┌──────────────────────┐
 │  Investor web app    │        │  Partner web app     │
 │  (Investor portal)   │        │  (Partner portal)    │
 └──────────┬───────────┘        └──────────┬───────────┘
            │  /api/investor/*              │  /api/partner/*
            ▼                               ▼
 ┌─────────────────────────────────────────────────────────┐
 │                  FilmXFund API (Go)                      │
 │   portal-scoped auth · investors · partners ·           │
 │   organizations · KYC · on-call (/api/oncall/*)         │
 └───────────────┬───────────────────────┬─────────────────┘
                 ▼                       ▼
           PostgreSQL               Redis (OTPs, sessions)
```

- **Two web applications**, one per portal, built and deployed independently
  ([ADR 0001](decisions/0001-separate-investor-and-partner-portals.md)).
- **One API** serves both portals. Every portal endpoint lives under its own prefix
  (`/api/investor/*`, `/api/partner/*`).
- **Shared design system.** Both apps use the same visual language and UI components so the brand
  is consistent; each app owns its own screens and copy.

## 2. Portal separation rules

| Rule | Why |
| --- | --- |
| Each portal has its **own users table** (`investor_users`, `partner_users`). | Investor and partner accounts have different data and lifecycles. |
| OTPs are **scoped to a portal**: a code requested on the investor portal cannot log in to the partner portal. | Prevents cross-portal login. |
| Each portal has its **own session cookie** (`inv_session_id`, `ptr_session_id`). | A person can be logged in to both portals at once without either session affecting the other. |
| The API **rejects a session from the wrong portal** (`403 session does not belong to this portal`). | The real security boundary is the API, not the web app. |
| A web app only calls its own portal's endpoints. | Keeps each app's surface small and auditable. |

The same phone number may hold an account on both portals: an investor who is also a filmmaker
logs in to each portal separately and has two independent accounts.

## 3. Current implementation status

| Component | Status | Notes |
| --- | --- | --- |
| API: investor auth & signup | Live | `/api/investor/auth/*`, `/api/investor/user`, `/api/investor/me` |
| API: partner auth & signup | In development | Routes exist; the partner account type is not yet registered, so login fails. See [Authentication](features/authentication.md#7-implementation-status). |
| API: organizations & KYC | In development | Service creates an organization with a `PENDING` KYC record; not exposed through a partner endpoint yet. |
| API: on-call organization update | Live | `PATCH /api/oncall/organization/:id` |
| Investor web app | In development | Today `frontend/` is a single Next.js app containing both portals' routes; auth screens are built for the investor portal. |
| Partner web app | Planned | To be split into its own app per ADR 0001. |
