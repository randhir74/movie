# Authentication

| | |
| --- | --- |
| **Status** | Filmera single-app login: Proposed · Code: Live as the investor login |
| **Surfaces** | Filmera app (admin panel sign-in: [ADM-001](administration-and-moderation.md)) |
| **Last reviewed** | 2026-12-04 |
| **Related** | [ADR 0002](../decisions/0002-passwordless-otp-login.md) · [ADR 0004](../decisions/0004-verified-contacts-and-primary-identifier-per-portal.md) · [ADR 0008](../decisions/0008-one-app-and-admin-panel.md) · [Profiles](profiles.md) |

## 1. Overview

Filmera uses passwordless login. The user enters a **contact** (a mobile number or an email),
receives a 6-digit one-time code and enters it. **One flow serves login and signup**: if the contact
isn't on any account yet, an account is created for it. A contact is stored only once it has been
verified with a code.

There is **one account per person** ([ADR 0008](../decisions/0008-one-app-and-admin-panel.md)).
Becoming a creator doesn't create a second account; it adds creator privileges to the same one.
The login screen asks for a **mobile number** ([ADR 0010](../decisions/0010-creator-signup-and-milestone-1-scope.md),
OQ-011 resolved). The API still accepts email, used later to add a contact (AUTH-015).

> On 2026-12-04 the investor naming was replaced in the API and the web app: one user type,
> `/api/auth/*`, the `users` table and the `session_id` cookie. Only the web app's folder name is
> left (OQ-014).

## 2. User stories

- As a **new user**, I want to sign up with just a contact and a code, then choose my name and
  username.
- As a **user who signed up with one contact**, I want to add the other one later and use either to
  log in.
- As a **returning user**, I want to log in without remembering a password.
- As a **viewer who becomes a creator**, I want to keep the same account.

## 3. Flows

### 3.1 Login and signup

```
Enter contact ─▶ Receive 6-digit code ─▶ Enter code
                                            │
             ┌──────────────────────────────┴───────────────────────┐
   contact already on an account                             contact is new
             │                                                       │
             ▼                                                       ▼
  Back to the page they came from              Account created with this verified contact
  (or the home feed)                           ─▶ choose name and username (PROF-001) ─▶ home feed
```

### 3.2 Adding the other contact (signed in)

```
Account settings ─▶ Add email / mobile number ─▶ Receive code ─▶ Enter code
                                                                    │
                          ┌─────────────────────────────────────────┴──────────────────────┐
                   contact is free                                  contact belongs to another account
                          │                                                                 │
                          ▼                                                                 ▼
        Contact attached; usable for login                  Refused: "This email is linked to another
                                                            account. Log in with it instead."
```

## 4. Requirements

### Login and signup

| ID | Requirement | Status |
| --- | --- | --- |
| AUTH-001 | A user logs in or signs up with a contact and a 6-digit one-time code; there are no passwords. | Live (API: phone or email · UI: phone) |
| AUTH-002 | Indian mobile numbers only for now (+91, 10 digits, starting 6–9). Input accepts pasted formats such as `+91 98765 43210` or `098765 43210`. | Replaced by AUTH-027 in the API (2026-12-04) |
| AUTH-003 | A code expires after **5 minutes**. The expiry shown to the user comes from the API, not from the app. | Live |
| AUTH-004 | A new code can be requested after **30 seconds**. The screen shows a countdown, then a "Resend code" action. | Live |
| AUTH-005 | A code allows **5 wrong attempts**. After each wrong attempt the user is told how many remain; after the last, the code is invalidated and a new one must be requested. | Live |
| AUTH-008 | After login, a returning user returns to the page that sent them to login, or to the home feed. Only same-site paths are accepted as return targets. | Live (returns to the dashboard until the feed exists) |
| AUTH-011 | Suspended or deleted accounts cannot log in; the user is told to contact support. | Live (API) |
| AUTH-014 | Verifying a code for a contact that has no account creates a new account holding that contact as verified. | Live |
| AUTH-024 | Filmera has **one account per person** and one login screen. The same contact cannot hold two accounts. Which contact types the screen offers, and in what order, follows [OQ-011](../open-questions.md). | Proposed |
| AUTH-025 | A login session is held in one HttpOnly cookie and lasts **7 days**. Logging out ends it. | Proposed |
| AUTH-027 | The login screen has a country code picker (flag and dial code), defaulting to India (+91). Numbers are validated for the chosen country and stored in international format (E.164, for example `+919876543210`). Only countries on a configured list are offered ([OQ-026](../open-questions.md)). | In development (API and UI built; testing) |
| AUTH-026 | Becoming a creator ([CRE-007](creator-onboarding.md)) changes the existing account's privileges; it never creates a second account or requires logging in again. | Proposed |

### Contacts

| ID | Requirement | Status |
| --- | --- | --- |
| AUTH-015 | A signed-in user can add the contact their account is missing (mobile number or email) by verifying it with a one-time code, under the same limits as AUTH-003–005. Either contact then logs them in. | API: Live · UI: Planned |
| AUTH-016 | A phone number or email is stored on an account **only after it is verified** with a code. No flow saves an unverified contact. | Live |
| AUTH-017 | A phone number or email belongs to at most one account. Adding a contact that another account already holds is refused with "This {email \| mobile number} is linked to another account. Log in with it instead." Accounts are never merged. | Live (API) |
| AUTH-018 | Emails are trimmed and compared case-insensitively (stored lower-case), so `Asha@Studio.in` and `asha@studio.in` are the same contact. | Proposed |
| AUTH-021 | Account status (`active`, `suspended`, `deleted`) is set only by the system or the platform team. No user-facing request can change it. | Live |
| AUTH-022 | Replacing or removing a verified contact, with verification of the new contact and an audit trail. | Planned (later release) |

### Deprecated

| ID | Requirement | Replaced by |
| --- | --- | --- |
| AUTH-006 | Codes, accounts and sessions are scoped to a portal; an investor code cannot log in to the partner portal. | AUTH-024 — one app, one account ([ADR 0008](../decisions/0008-one-app-and-admin-panel.md)) |
| AUTH-007 | Each portal keeps its own session (HttpOnly cookie, 7 days); logging out of one doesn't affect the other. | AUTH-025 |
| AUTH-009 | Investor signup collects first name, last name and optional email. | AUTH-020, AUTH-015 ([ADR 0004](../decisions/0004-verified-contacts-and-primary-identifier-per-portal.md)) |
| AUTH-010 | Partner signup collects names, email and organization name, then creates the organization with a `PENDING` KYC record. | AUTH-019 |
| AUTH-012 | The API accepts email as the login identifier; the portals offer phone only. | AUTH-001, AUTH-013 |
| AUTH-013 | The investor login screen asks for a mobile number first, with "Use email instead" (and, earlier, the partner screen email first). | AUTH-024, pending OQ-011 |
| AUTH-019 | Partner signup asks for nothing beyond the verified email; it creates the organization and its `PENDING` KYC record, then offers organization setup. | Organizations are deprecated ([ADR 0007](../decisions/0007-pivot-to-film-social-video-platform.md)); new users choose a name and username (PROF-001) |
| AUTH-020 | Investor signup collects first and last name. | PROF-001 |
| AUTH-023 | The partner portal accepts only an email for login and signup. | AUTH-024 — there is no partner portal ([ADR 0008](../decisions/0008-one-app-and-admin-panel.md)) |

## 5. Business rules

- **Every stored contact is verified.** The product can rely on any phone or email it holds to
  reach the user.
- **Not revealing account existence.** Whether a contact already has an account is revealed only
  after the code is verified. The exception is AUTH-017: the user has already proved they own the
  contact by the time they are refused.
- **Access, not privileges.** Account status decides whether someone may log in. What they may
  *do* (for example publish) is decided by creator privileges, never by account status.
- **Errors explain the fix.** For example "That code is incorrect. You have 2 attempts left." —
  never only "Invalid OTP".

## 6. Screens

| Screen | Filmera state | Exists in code (old model) |
| --- | --- | --- |
| Enter contact (+ invalid input state) | Pending OQ-011 | Mobile number (an email step exists in the shared login flow but no screen uses it) |
| Enter code (+ incorrect-code and resend states) | Carries over | Built |
| Choose name and username | [PROF-001](profiles.md), not designed | Investor: first/last name only |
| Add a contact (signed in), incl. "linked to another account" | Not designed | Not built |

## 7. Implementation status

| Area | State |
| --- | --- |
| API endpoints | `POST /api/auth/otp/send`, `/api/auth/otp/verify` (`phone_number` or `email`; the phone number wins if both are sent; responds with `is_new_user`), `/api/auth/logout`, `GET /api/me` (includes username, photo URL and creator status), and, signed in, `POST /api/contacts/otp/send` and `/api/contacts/otp/verify`. |
| Phone numbers | Validated per country with libphonenumber and stored in E.164; only countries in `auth.allowed_phone_regions` (India for now) can sign up (AUTH-027, OQ-026). |
| Codes | Scoped by user type **and purpose** (login vs. adding a contact), so a login code can't attach a contact. Limits AUTH-003–005 apply to both. |
| Accounts | One table, `users`, with an optional verified `email`. Session cookie `session_id`. |
| UI | `frontend/investor_portal`: "Join as a creator" login with a country code picker (India for now), code entry, then profile setup for new users. The app folder is still named `investor_portal` (OQ-014). |
| Code delivery | Codes are not yet delivered by SMS or email (no provider integrated); local development uses a fixed code. |
