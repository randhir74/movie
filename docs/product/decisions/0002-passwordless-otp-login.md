# 0002 — Passwordless OTP login

| | |
| --- | --- |
| **Status** | Accepted · Amended by [0004](0004-verified-contacts-and-primary-identifier-per-portal.md) (primary identifier per portal) |
| **Date** | 2026-10-23 |
| **Deciders** | Product team |

## Context

Our users are in India, where mobile-number login with a one-time code is the norm. Passwords add
friction at signup, create reset flows to support, and are a frequent source of account takeover.

## Decision

Both portals log users in with a **6-digit one-time code** sent to their mobile number (the API also
supports email). **One flow covers login and signup**: if the number is new on that portal, an
account is created after the code is verified and the user completes their details.

Limits (configurable per environment): code valid for 5 minutes, resend after 30 seconds, 5 wrong
attempts before the code is invalidated. The API returns these values so the UI never hard-codes them.

## Consequences

- Fast signup with no password to remember or reset.
- Whether a number has an account is revealed only after the code is verified.
- SMS delivery becomes a critical dependency (provider still to be integrated).
- Local development uses a fixed code; this is refused by configuration outside the local environment.
