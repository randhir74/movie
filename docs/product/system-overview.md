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

The same phone number or email may hold an account on both portals: an investor who is also a filmmaker
logs in to each portal separately and has two independent accounts.

## 3. Current implementation status

| Component | Status | Notes |
| --- | --- | --- |
| API: investor auth & signup | Live | `/api/investor/auth/*`, `/api/investor/user`, `/api/investor/me` |
| API: partner auth & signup | Live | `/api/partner/auth/*`, `/api/partner/me`; no signup details step. |
| API: add a contact | Live | `/api/{portal}/contacts/otp/*` (signed in) |
| API: organizations & KYC | In development | Organization + `PENDING` KYC are created at partner signup; KYC submission and review are not built. |
| API: on-call organization update | Live | `PATCH /api/oncall/organization/:id` |
| Investor web app | In development | `frontend/investor_portal` (port 3000): phone login, signup (name), placeholder dashboard, and for now the public landing, films and legal pages (OQ-008). |
| Partner web app | In development | `frontend/partner_portal` (port 3001): phone login straight to a placeholder dashboard. Email-first login (AUTH-013) is not built yet. |
| Shared frontend code | Live | `frontend/shared`: design system, API client and the login flow, used by both apps as source in one pnpm workspace. |
