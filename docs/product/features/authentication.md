# Authentication

| | |
| --- | --- |
| **Status** | Investor portal: Live · Partner portal: In development |
| **Portals** | Investor, Partner |
| **Last reviewed** | 2026-10-23 |
| **Related** | [ADR 0001](../decisions/0001-separate-investor-and-partner-portals.md) · [ADR 0002](../decisions/0002-passwordless-otp-login.md) |

## 1. Overview

Both portals use the same passwordless login: the user enters a mobile number, receives a 6-digit
one-time code and enters it. **One flow serves login and signup** — if the number has no account
on that portal yet, one is created and the user is asked for their details.

Each portal has its own login screen, accounts and session. Users never choose "investor" or
"partner" inside a form; the portal they are in decides that.

## 2. User stories

- As a **new investor**, I want to sign up with just my mobile number so I can start browsing quickly.
- As a **returning user**, I want to log in without remembering a password.
- As a **partner**, I want my login to take me straight into the partner portal.
- As someone who is **both an investor and a filmmaker**, I want to be logged in to both portals at
  the same time without one logging me out of the other.

## 3. Flow

```
Enter mobile number ─▶ Receive 6-digit code ─▶ Enter code
                                                   │
                     ┌─────────────────────────────┴──────────────────────────────┐
              number already has an account                         number is new on this portal
                     │                                                              │
                     ▼                                                              ▼
   Back to the page they came from (or dashboard)        Complete signup (portal-specific details)
                                                                                    │
                                                                                    ▼
                                                                                Dashboard
```

A user who verified their code but left before completing signup is sent to the signup step the
next time they enter the portal.

## 4. Requirements

| ID | Requirement | Portal | Status |
| --- | --- | --- | --- |
| AUTH-001 | A user logs in or signs up with a mobile number and a 6-digit one-time code; there are no passwords. | Both | Investor: Live · Partner: In development |
| AUTH-002 | Indian mobile numbers only for now (+91, 10 digits, starting 6–9). Input accepts pasted formats such as `+91 98765 43210` or `098765 43210`. | Both | Live |
| AUTH-003 | A code expires after **5 minutes**. The expiry shown to the user comes from the API, not from the app. | Both | Live |
| AUTH-004 | A new code can be requested after **30 seconds**. The screen shows a countdown, then a "Resend code" action. | Both | Live |
| AUTH-005 | A code allows **5 wrong attempts**. After each wrong attempt the user is told how many remain; after the last, the code is invalidated and a new one must be requested. | Both | Live |
| AUTH-006 | Codes, accounts and sessions are scoped to a portal. An investor code cannot log in to the partner portal, and vice versa. | Both | Live (API) |
| AUTH-007 | Each portal keeps its own session (HttpOnly cookie, 7 days). Logging out of one portal does not affect the other. | Both | Investor: Live · Partner: In development |
| AUTH-008 | After login, a returning user returns to the page that sent them to login, or to the portal dashboard. Only same-site paths are accepted as return targets. | Both | Investor: Live |
| AUTH-009 | **Investor signup** collects first name, last name and optional email. | Investor | Live |
| AUTH-010 | **Partner signup** collects the partner's first name, last name, email and the organization's name, then creates the organization with a `PENDING` KYC record (see [Partner onboarding](partner-onboarding.md)). | Partner | In development |
| AUTH-011 | Suspended or deleted accounts cannot log in; the user is told to contact support. | Both | Live (API) |
| AUTH-012 | The API also accepts **email** as the login identifier (exactly one of phone or email per request). The portals currently offer phone only. | Both | API: Live · UI: Proposed |

## 5. Business rules

- **Not revealing account existence.** Whether a number already has an account is only revealed
  after the code is verified.
- **One identity per portal.** The same phone number may have both an investor and a partner
  account; they are independent.
- **Errors explain the fix.** For example "That code is incorrect. You have 2 attempts left." —
  never only "Invalid OTP".

## 6. Screens

| Screen | Investor portal | Partner portal |
| --- | --- | --- |
| Enter mobile number (+ invalid-number state) | Built | Planned |
| Enter code (+ incorrect-code and resend states) | Built | Planned |
| Complete signup | Built (first/last name, email) | Planned (adds organization name) |

Each auth screen shows which portal the user is in and links to the other portal
("Raising funds for a film? Go to the filmmaker portal").

## 7. Implementation status

| Area | State |
| --- | --- |
| API endpoints | `POST /api/{portal}/auth/otp/send`, `POST /api/{portal}/auth/otp/verify`, `POST /api/{portal}/auth/logout`, `GET /api/{portal}/me`, `POST /api/{portal}/user` |
| Investor portal | Working end to end (API + UI). |
| Partner portal — API | Routes are registered, but no partner account type is plugged into the login service (`cmd/api/main.go`), so `otp/send` returns "unknown user type". Partner signup currently saves only `org_name` and `email` on the partner user and does not create the organization or KYC record. |
| Partner portal — UI | Not started; waits for the separate partner web app ([ADR 0001](../decisions/0001-separate-investor-and-partner-portals.md)). |
| Email login (UI) | Not offered; see AUTH-012. |
