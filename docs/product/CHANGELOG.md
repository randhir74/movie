# Changelog

Changes to the product documentation, newest first. Use the requirement IDs and decision numbers
so each entry can be traced.

## 2026-10-23 — Separate portal apps

- The frontend is now two apps per ADR 0001: `investor_portal` and `partner_portal`, sharing a
  `shared` package. ADR 0001's migration note marked done.
- Partner portal UI: phone login Live (AUTH-001); screens table and implementation status in
  Authentication updated. The signup intent choice is gone from the investor app.
- System overview: web app rows updated. Public pages stay in the investor app until OQ-008 is
  decided.

## 2026-10-23 — Partner login and contacts built

- API Live: partner login (account, organization and `PENDING` KYC created together),
  add-a-contact on both portals, contacts stored only once verified, account status not
  user-settable. AUTH-001, 007, 014–017, 019–021 and ORG-001, 002, 013 statuses updated.
- Investor signup no longer accepts an email (AUTH-020 Live).
- Implementation status sections in Authentication, Partner onboarding, Data model and System
  overview updated.

## 2026-10-23 — Contacts and partner signup

- Accepted ADR 0004: contacts are stored only once verified; the partner portal leads with email
  and the investor portal with mobile number, accepting the other; contacts are unique per portal
  and accounts are never merged; account status means access only.
- Authentication: AUTH-001 broadened to email or mobile; added AUTH-013–AUTH-022; deprecated
  AUTH-009, AUTH-010 and AUTH-012.
- Partner onboarding: signup collects no details; organization details move into KYC (ORG-012);
  the organization's email is the partner's verified email (ORG-013); ORG-001, ORG-003 and ORG-010
  updated (ORG-010 Proposed → Planned).
- Resolved OQ-001. Funding prerequisites are explicitly deferred to the fundraising and investment
  features.
- Data model, glossary (Contact, Primary identifier, Account status), system overview and partner
  activation measure updated to match.

## 2026-10-23 — Initial documentation

- Created the product documentation set: overview, glossary, system overview, data model,
  feature specs (authentication, partner onboarding, film proposals, investor discovery &
  investment), open questions.
- Accepted ADR 0001 (separate investor and partner portals with separate web apps),
  ADR 0002 (passwordless OTP login) and ADR 0003 (organization KYC for partners first).
- Removed the signup "Invest / Raise funds" choice from the product (superseded by ADR 0001).
- Recorded current implementation status: investor auth Live; partner auth, organization and KYC
  In development; proposals and investment Planned.
