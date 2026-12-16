# 0004 — Verified contacts, with a primary identifier per portal

| | |
| --- | --- |
| **Status** | Accepted; partner login amended by [0005](0005-partner-login-by-email-only.md). Per-portal parts (decisions on which identifier each portal leads with) superseded by [0008](0008-one-app-and-admin-panel.md); verified-contacts-only still applies |
| **Date** | 2026-10-23 |
| **Deciders** | Product team |
| **Amends** | [0002](0002-passwordless-otp-login.md) (which identifier each portal leads with) |

## Context

[ADR 0002](0002-passwordless-otp-login.md) made login passwordless and phone-led, with email
supported by the API only. The two portals serve different people:

- A **partner** acts for an organization, and an organization must have a registered email.
  Filmmakers and production companies expect to sign in with their work email.
- An **investor** is an individual. In India, a mobile number is the expected way to sign in.

People should also be able to look around a portal with whichever contact they have at hand,
without being asked for details they don't need yet. Until now, investor signup also accepted an
email that was never verified, which then sat on the account as if it were confirmed.

## Decision

1. **Every contact on an account is verified.** A phone number or email is stored on an account
   only after the user proves they own it with a one-time code. Login and signup happen only
   through a one-time code. No unverified contact is ever saved.
2. **Each portal leads with a different identifier.** The other one is always available:

   | Portal | Shown first | Also accepted |
   | --- | --- | --- |
   | Partner | Email | Mobile number |
   | Investor | Mobile number | Email |

3. **One verified contact is enough to sign up and explore.** A signed-in user can add the missing
   contact later by verifying it with a code. From then on, either contact signs them in.
4. **Contacts are unique within a portal, and accounts are never merged.** Suppose a user tries to
   add a contact that already belongs to another account on the same portal. The request is refused,
   and they are told to log in with that contact instead.
5. **Partner signup asks for nothing beyond the verified contact.** The first successful
   verification creates the partner account, its organization and the organization's `PENDING`
   KYC record. Organization details are collected as part of KYC, not at signup. A partner is never
   blocked from the portal for missing them.
6. **The organization's registered email is the partner's verified email.** If the partner signed
   up with a mobile number, the organization has no email until they verify one.
7. **Account status means access only** (`active`, `suspended`, `deleted`). Only the system or
   operations set it, never the user. Verification progress lives on the KYC record.
8. **Changing or removing a verified contact is out of scope** for this release.

## Consequences

- Every contact the product holds can be trusted to reach the user. This matters for KYC,
  notices and, later, money movement.
- Both portals need an "add a contact" flow for signed-in users. The flow covers sending a code,
  verifying it, and handling the "already linked to another account" case.
- Email delivery of codes becomes a dependency for the partner portal, alongside SMS.
- Partner users and investors must both allow either contact to be absent. At least one is always
  present.
- Partner signup has no details step, so the partner lands on the dashboard straight after their
  first code.
- The investor signup form drops its optional email field. Email is added through the verified
  "add a contact" flow instead.
- What each portal requires before money moves is deliberately left out of this decision. The
  direction so far: a verified phone for investing; a verified organization email and completed KYC
  for fundraising. It will be specified with the fundraising and investment features.
