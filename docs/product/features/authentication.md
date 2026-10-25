# Authentication

| | |
| --- | --- |
| **Status** | API: Live (both portals) · UI: Live (investor: phone, partner: email) |
| **Portals** | Investor, Partner |
| **Last reviewed** | 2026-10-25 |
| **Related** | [ADR 0001](../decisions/0001-separate-investor-and-partner-portals.md) · [ADR 0002](../decisions/0002-passwordless-otp-login.md) · [ADR 0004](../decisions/0004-verified-contacts-and-primary-identifier-per-portal.md) · [ADR 0005](../decisions/0005-partner-login-by-email-only.md) |

## 1. Overview

Both portals use passwordless login. The user enters a **contact** (a mobile number or an email),
receives a 6-digit one-time code and enters it. **One flow serves login and signup.** If the contact
isn't on any account in that portal yet, an account is created for it.

Each portal accepts the identifiers that fit its users:

| Portal | Login and signup with | Can be added later (AUTH-015) |
| --- | --- | --- |
| Partner | Email only: the email domain ties the partner to their organization ([ADR 0005](../decisions/0005-partner-login-by-email-only.md)) | Mobile number, for notices only, not for login |
| Investor | Mobile number first, email also accepted | The missing one; either then logs in |

A contact is stored on an account only once it has been verified with a code.

Each portal has its own login screen, accounts and session. Users never choose "investor" or
"partner" inside a form; the portal they are in decides that.

## 2. User stories

- As a **new partner**, I want to sign up with my work email and start exploring straight away,
  without filling in company details first. (Partners can't sign up with a mobile number.)
- As a **new investor**, I want to sign up with just my mobile number.
- As an **investor who signed up with one contact**, I want to add the other one later and use
  either to log in.
- As a **returning user**, I want to log in without remembering a password.
- As someone who is **both an investor and a filmmaker**, I want to be logged in to both portals at
  the same time without one logging me out of the other.

## 3. Flows

### 3.1 Login and signup

```
Enter contact (partner: email; investor: mobile number or email) ─▶ Receive 6-digit code ─▶ Enter code
                                                            │
                    ┌───────────────────────────────────────┴────────────────────────┐
           contact already on an account                                   contact is new on this portal
                    │                                                                  │
                    ▼                                                                  ▼
  Back to the page they came from (or dashboard)            Account created with this verified contact
                                                                                       │
                                                ┌──────────────────────────────────────┴─────────────┐
                                           Partner portal                                     Investor portal
                                                │                                                    │
                          Organization + PENDING KYC created; dashboard           Complete signup (name); dashboard
```

If an investor verified their code but left before completing signup, they are sent to the signup
step the next time they enter the portal.

### 3.2 Adding the other contact (signed in)

```
Account settings ─▶ Add email / mobile number ─▶ Receive code ─▶ Enter code
                                                                    │
                          ┌─────────────────────────────────────────┴──────────────────────┐
              contact free on this portal                               contact belongs to another account
                          │                                                                 │
                          ▼                                                                 ▼
        Contact attached; usable for login                  Refused: "This email is linked to another
                                                            account. Log in with it instead."
```

## 4. Requirements

### Login and signup

| ID | Requirement | Portal | Status |
| --- | --- | --- | --- |
| AUTH-001 | A user logs in or signs up with a contact and a 6-digit one-time code; there are no passwords. Partners use an email (AUTH-023); investors a mobile number or email. | Both | API: Live · UI: investor phone Live, investor email Planned, partner email Live |
| AUTH-002 | Indian mobile numbers only for now (+91, 10 digits, starting 6–9). Input accepts pasted formats such as `+91 98765 43210` or `098765 43210`. | Both | Live |
| AUTH-003 | A code expires after **5 minutes**. The expiry shown to the user comes from the API, not from the app. | Both | Live |
| AUTH-004 | A new code can be requested after **30 seconds**. The screen shows a countdown, then a "Resend code" action. | Both | Live |
| AUTH-005 | A code allows **5 wrong attempts**. After each wrong attempt the user is told how many remain; after the last, the code is invalidated and a new one must be requested. | Both | Live |
| AUTH-006 | Codes, accounts and sessions are scoped to a portal. An investor code cannot log in to the partner portal, and vice versa. | Both | Live (API) |
| AUTH-007 | Each portal keeps its own session (HttpOnly cookie, 7 days). Logging out of one portal does not affect the other. | Both | Live (API) |
| AUTH-008 | After login, a returning user returns to the page that sent them to login, or to the portal dashboard. Only same-site paths are accepted as return targets. | Both | Investor: Live |
| AUTH-011 | Suspended or deleted accounts cannot log in; the user is told to contact support. | Both | Live (API) |
| AUTH-013 | The investor login screen asks for a **mobile number first**, with "Use email instead". | Investor | Planned |
| AUTH-023 | The partner portal accepts **only an email** for login and signup; the screen has a single email field. A mobile number sent to the partner login API is ignored, and a request without an email is rejected ([ADR 0005](../decisions/0005-partner-login-by-email-only.md)). | Partner | Live |
| AUTH-014 | Verifying a code for a contact that has no account on that portal creates a new account holding that contact as verified. | Both | Live (API) |

### Signup details

| ID | Requirement | Portal | Status |
| --- | --- | --- | --- |
| AUTH-019 | **Partner signup** asks for nothing beyond the verified email. Creating the partner account also creates its organization and the organization's `PENDING` KYC record ([ORG-001](partner-onboarding.md), [ORG-002](partner-onboarding.md)). The partner is then offered optional, skippable organization setup ([ORG-015](partner-onboarding.md)) before the dashboard. | Partner | Live |
| AUTH-020 | **Investor signup** collects first name and last name. It does not ask for an email; the investor adds one through AUTH-015. | Investor | Live |

### Contacts

| ID | Requirement | Portal | Status |
| --- | --- | --- | --- |
| AUTH-015 | A signed-in user can add the contact their account is missing (mobile number or email) by verifying it with a one-time code, under the same limits as AUTH-003–005. On the investor portal either contact then logs them in; a partner's added mobile number is for notices only (AUTH-023). | Both | API: Live · UI: Planned |
| AUTH-016 | A phone number or email is stored on an account **only after it is verified** with a code. No flow saves an unverified contact. | Both | Live |
| AUTH-017 | A phone number or email belongs to at most one account per portal. Adding a contact that another account on the same portal already holds is refused with "This {email \| mobile number} is linked to another account. Log in with it instead." Accounts are never merged. | Both | Live (API) |
| AUTH-018 | Emails are trimmed and compared case-insensitively (stored lower-case), so `Asha@Studio.in` and `asha@studio.in` are the same contact. | Both | Proposed |
| AUTH-021 | Account status (`active`, `suspended`, `deleted`) is set only by the system or by operations. No user-facing request can change it. | Both | Live |
| AUTH-022 | Replacing or removing a verified contact, with verification of the new contact and an audit trail. | Both | Planned (later release) |

### Deprecated

| ID | Requirement | Replaced by |
| --- | --- | --- |
| AUTH-009 | Investor signup collects first name, last name and optional email. | AUTH-020, AUTH-015 — an unverified email is no longer accepted ([ADR 0004](../decisions/0004-verified-contacts-and-primary-identifier-per-portal.md)) |
| AUTH-010 | Partner signup collects first name, last name, email and organization name, then creates the organization with a `PENDING` KYC record. | AUTH-019 — no names are collected; organization details move to KYC |
| AUTH-012 | The API accepts email as the login identifier; the portals offer phone only. | AUTH-001, AUTH-013 |
| AUTH-013 (partner part) | The partner login screen asks for an email first, with "Use mobile number instead". | AUTH-023 — partners log in by email only ([ADR 0005](../decisions/0005-partner-login-by-email-only.md)) |

## 5. Business rules

- **Every stored contact is verified.** The product can rely on any phone or email it holds to
  reach the user.
- **Not revealing account existence.** Whether a contact already has an account is revealed only
  after the code is verified. The exception is AUTH-017: the user has already proved they own the
  contact by the time they are refused.
- **One identity per portal.** The same phone number or email may have both an investor and a
  partner account; they are independent.
- **Access, not progress.** Account status decides whether someone may log in. What they may *do*
  is decided by KYC and verified contacts, never by account status.
- **Errors explain the fix.** For example "That code is incorrect. You have 2 attempts left." —
  never only "Invalid OTP".
- **Money actions are out of scope here.** Which verified contacts and KYC are needed before
  investing or fundraising will be specified with those features
  ([ADR 0004](../decisions/0004-verified-contacts-and-primary-identifier-per-portal.md), Consequences).

## 6. Screens

| Screen | Investor portal | Partner portal |
| --- | --- | --- |
| Enter contact (+ invalid input state) | Built for mobile number; email option planned | Built: email only |
| Enter code (+ incorrect-code and resend states) | Built | Built |
| Complete signup | Built (first/last name) | None required; optional organization setup ([ORG-015](partner-onboarding.md)) |
| Add a contact (signed in), incl. "linked to another account" | Planned | Planned |

Each auth screen shows which portal the user is in and links to the other portal
("Raising funds for a film? Go to the filmmaker portal").

## 7. Implementation status

| Area | State |
| --- | --- |
| API endpoints | Per portal: `POST /api/{portal}/auth/otp/send`, `/auth/otp/verify` (`phone_number` or `email`; on the investor portal the phone number wins if both are sent; the partner portal takes `email` only and ignores `phone_number`), `/auth/logout`, `GET /api/{portal}/me`, and, signed in, `POST /api/{portal}/contacts/otp/send` and `/contacts/otp/verify`. Investor only: `POST /api/investor/user` (name). |
| Codes | Scoped by portal **and purpose** (login vs. adding a contact), so a login code can't attach a contact. Same limits for both (AUTH-003–005). |
| Contact errors | Adding a contact that another account holds: `409` with "This {email \| mobile number} is linked to another account. Log in with it instead." Adding a second contact of a type the account already has: `409`. |
| Partner portal — API | Live. The first login creates the partner, an empty organization and its `PENDING` KYC record in one transaction; `/partner/me` shows `kyc_status: PENDING`. Verified end to end against a local instance. |
| Investor portal — UI | Phone login and signup (name only). No "Use email instead" option (AUTH-013) or add-contact screen (AUTH-015) yet. |
| Partner portal — UI | Its own app (`frontend/partner_portal`). After the first email login, the partner is offered skippable organization setup (`/onboarding`); returning partners go straight to the dashboard. Add-contact (AUTH-015) screen not built yet. |
| Code delivery | Codes are not yet delivered by SMS or email (no provider integrated); local development uses a fixed code. |
