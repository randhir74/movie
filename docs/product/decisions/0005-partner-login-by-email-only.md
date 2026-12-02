# 0005 — Partners log in and sign up by email only

| | |
| --- | --- |
| **Status** | Superseded by [0008](0008-one-app-and-admin-panel.md) (there is no partner portal) |
| **Date** | 2026-10-25 |
| **Deciders** | Product team |
| **Amends** | [0004](0004-verified-contacts-and-primary-identifier-per-portal.md) (decisions 2, 3 and 6, for the partner portal) |

## Context

[ADR 0004](0004-verified-contacts-and-primary-identifier-per-portal.md) let partners sign up and
log in with either a mobile number or an email, leading with email. But a partner acts for an
organization, and the organization's email domain is the only way we can tie a partner to it.
A partner who signs up with a mobile number gives us nothing that links them to an organization.

## Decision

1. **The partner portal accepts only an email for login and signup.** The login API ignores a
   mobile number sent to the partner portal and asks for an email.
2. **Every partner account, and so every organization, has a verified email from the start.**
   The organization's registered email is the partner's login email (unchanged from 0004).
3. **A partner may still add a mobile number** through the verified "add a contact" flow (AUTH-015).
   It is a contact for notices, not a way to log in.
4. **The investor portal is unchanged.** It leads with mobile number and also accepts email.

## Consequences

- No partner or organization can exist without an email, so ORG-013 holds from signup onward.
- The partner login screen has a single email field and no "Use mobile number instead" option.
- Email delivery of codes is required before the partner portal can go live (no SMS fallback).
- Free email providers (for example gmail.com) are still accepted. Whether to reject or flag them
  as part of organization verification is open (OQ-009).
