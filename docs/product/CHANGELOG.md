# Changelog

Changes to the product documentation, newest first. Use the requirement IDs and decision numbers
so each entry can be traced.

## 2026-12-11 — Casting & hiring module; Hirer role; competitor teardown (Proposed)

- New [casting-and-hiring.md](features/casting-and-hiring.md): a **Hirer** verified account type, casting
  calls, **video auditions** visible only to the call's verified hirer, an opt-in talent pool, and the
  **Filmera Pro web** hirer surface (gated, hidden from normal users). Requirement area **CAST** (CAST-001..009).
- **Trust & safety made core:** mandatory hirer verification, talent consent/control, minor protection —
  framed as a moat, since unverified "producers" + private auditions is a predator/scam risk.
- Business model updated: the Hirer role + "one graph, two surfaces" (talent in-app, hirers on web, not two
  apps) + the competitor wedge (content app = cheaper/richer/stickier talent supply than a casting database).
- New [competitor-teardown.md](competitor-teardown.md) template (Talentrack, LetsFAME, Castkro, Kinosphere,
  Movie Audition). Added OQ-031 (hirer verification standard), OQ-032 (minors policy). Glossary: Hirer,
  Casting call, Video audition.

## 2026-12-11 — Business model and participation ladder (Proposed)

- New [business-model.md](business-model.md): the strategic bet (professional network + marketplace, bet B,
  with an open consumer funnel), the moat and monetisation candidates, and the **Author → Creator →
  Verified Pro** participation ladder. Proposes **opening posting to everyone** (superseding creator-gated
  posting) and repurposing the creator-application/review flow as the **Verified Pro** process.
- Verification principle recorded: verify **identity + professional credibility, not popularity**. OAuth
  proves account ownership; the linked account's own official/verified status + film credentials prove it;
  follower count is triage only. External blue checks (now largely paid via Meta Verified) count as
  identity evidence, **not** an automatic Pro grant.
- Added OQ-027..OQ-030 (earned-Creator thresholds; external-verification auto-grant; first monetisation
  wedge; evidence standard for non-social pros). A decision record is still to be written once the bet and
  ladder are locked; glossary, data model and creator-onboarding specs to be revised then.
- Added §6.1 **Verification playbook**: referenced claims (named title + role + verifiable link, not free
  text), AI used **with source access as researcher/triage, never the final judge**, a **claimant-link**
  (OAuth-owned, publicly-associated account) to stop impostors wearing real credits, photo/liveness as
  identity-only, human grants the badge, plus a reviewer checklist and a biometrics/vendor compliance note.

## 2026-12-04 — Web app restyled to the Stitch designs; Next.js 16.5.0

- The web app now follows the Stitch "Cinematic Editorial" design system: Newsreader headings,
  uppercase field labels, 8px controls and 12px cards. Login is a single column with a film-set
  hero; the FilmXFund split brand panel, posters, quote and support bar were removed.
- Next.js upgraded from 16.4.2 to 16.5.0 because of a published security advisory.

## 2026-12-04 — Milestone 1 web screens built

- Web app: login with a country code picker, three-step profile setup (about you, craft, work;
  "Submit for review" creates the creator application), the profile page with the review status, and
  edit profile. The app now uses `/api/*` and the `session_id` cookie, and is branded "Filmera"
  (working name). Old investor signup and dashboard pages removed.
- PROF, CRE-011/012 and AUTH-027 statuses: API and UI built, in testing.

## 2026-12-04 — Milestone 1 API built

- Data model: the agreed structure is built — `users` for everyone; `creators` (one per applicant,
  statuses SUBMITTED, CHANGES_REQUESTED, APPROVED, REJECTED, DEACTIVATED, REVOKED),
  `creator_social_profiles`, `creator_work_links`, `categories` and `creator_categories`.
- Profiles: PROF-001, 002, 008–013 and 015–018 In development (API built, UI not yet).
- Creator onboarding: CRE-011 and CRE-012 In development.
- Authentication: AUTH-027 In development (country allowlist, E.164); AUTH-002 replaced in the API.
  The API no longer uses investor naming (`/api/auth/*`, `/api/me`, `users`, `session_id`).
- OQ-014 partly resolved: only renaming the web app remains.
- Known gaps: photo metadata (such as GPS location) is not stripped yet; the web app still calls the
  old API paths until the milestone 1 screens are built.

## 2026-12-02 — International mobile numbers

- Authentication: AUTH-027 added (Planned, milestone 1): country code picker, numbers stored in E.164, countries from a configured list. AUTH-002 (India only) to be replaced by it. OQ-026 opened (launch countries).

## 2026-12-02 — Social media profiles and work links in profile setup

- Profiles: PROF-015 (social media profiles: Instagram, YouTube, Facebook, X, LinkedIn, Other) and
  PROF-016 (several links to the creator's best work) added, Planned for milestone 1. PROF-017
  (limits 6 and 5, https only) and PROF-018 (at least one of either) added, Proposed.
- Creator onboarding: CRE-002 now refers to these instead of a required work sample and handle.

## 2026-12-02 — Milestone 1 scope: creator signup and profiles

- ADR 0010: milestone 1 is the only work in progress; people sign up directly as creators with a
  mobile number and one-time code; profile setup (username, categories, photo, bio) submits the
  creator application; creators wait for approval; posts are photos or videos from milestone 3
  (supersedes point 3 of ADR 0009); creators can message any user.
- Profiles: PROF-001, 002 Planned; PROF-008 and 013 added (Planned); PROF-009–012 and 014 added
  (Proposed: category limit, username rules, bio length, photo rules, public visibility).
- Creator onboarding: CRE-011 and CRE-012 added (Planned, milestone 1); CRE-002 allows several
  categories.
- Authentication, Messaging, Videos, Data model, Glossary and Overview updated.
- OQ-011 (mobile number) and OQ-025 (several categories) resolved.

## 2026-12-02 — Delivery milestones, talent discovery and messaging

- ADR 0009: seven delivery milestones built in order, with a private beta after milestone 4;
  professionals are creators in a hiring category, not a separate account type; content is
  modelled as posts (video only at launch); everything is free at launch; messaging comes after
  talent discovery and is real-time over WebSockets; creator approval is a manual review.
- Overview: Professional persona, delivery milestones (§5.1), phases 2 and 3 updated.
- New specs, Proposed: Talent discovery (TAL-001–009) and Messaging (MSG-001–008; MSG-001 Planned).
  New prefixes TAL and MSG.
- Creator onboarding: CRE-002 now requires at least one work sample and one social media handle
  (Planned); manual review and launch categories added to the business rules.
- Data model: Video becomes Post with a media type; after-V1 entities added. Glossary terms added.
- Open questions: OQ-012 partly answered; OQ-023–025 opened.

## 2026-12-02 — Deprecated code removed

- The partner portal app, partner accounts and endpoints, organizations, KYC, verification cases
  and documents, document review and the on-call API were removed from the code. The investor
  `kyc_status` field and the investment copy and pages (risk disclosure, films) were removed too.
- Implementation status updated in Authentication, System overview, Data model and Glossary.
  OQ-014 partly resolved: renaming the remaining investor login for the single app is still open.

## 2026-12-02 — Pivot to Filmera, a film and entertainment social video platform

- ADR 0007: the product changes from a film-financing marketplace (FilmXFund) to Filmera (working
  name), a social and professional video platform for film and entertainment. Supersedes ADR 0003
  and 0006. Source: the [product blueprint](filmera_product_blueprint.md).
- ADR 0008: one app for viewers and creators plus an internal admin panel. Supersedes ADR 0001;
  the per-portal parts of ADR 0004 and all of ADR 0005 are superseded.
- Overview, glossary, system overview and data model rewritten for Filmera. Roadmap phases 0–7 and
  V1 scope added (Proposed).
- New feature specs, all Proposed: Profiles (PROF-001–007), Creator onboarding (CRE-001–010),
  Videos (VID-001–012), Social engagement (SOC-001–009), Feed and search (FEED-001–007),
  Administration and moderation (ADM-001–009).
- Partner onboarding (ORG), Film proposals (PROP) and Investor discovery & investment (INV)
  Deprecated, with all their requirements.
- Authentication: AUTH-024–026 added (Proposed); AUTH-006, 007, 013, 019, 020 and 023 Deprecated;
  AUTH-001, 008, 014, 015, 017 and 021 reworded for one account per person.
- Open questions: OQ-002–010 closed as no longer applicable; OQ-011–022 opened.

## 2026-10-26 — Document review rolls up to the KYC

- ADR 0006: a decision on a verification document sets its case to the same status and recomputes
  the KYC from all its cases, in one transaction, whatever the source (operations now, a provider
  such as Decentro later). `APPROVED` renamed `VERIFIED` for documents and cases.
- ORG-018 added (Live, on-call API `PATCH /api/oncall/verification-documents/:id`). ORG-009 partly
  live. Data model gains the verification case and document lifecycle; KYC `VERIFIED` and
  `REQUIRES_ACTION` are now computed. OQ-010 opened (whole-KYC rejection).

## 2026-10-25 — Organization setup after first login

- ORG-015 (Live): new partners are offered a skippable organization setup screen after their first
  login; partners save their own details through `GET`/`PATCH /api/partner/organization`.
- ORG-016 (Live): dashboard reminder until the legal name and type are set.
- ORG-017 (Live): the registration number depends on the organization type; CIN, LLPIN and GSTIN
  formats checked in the app and API; a taken value is reported on its field. Proposed answer
  to OQ-002.
- ORG-012 reworded: details may be entered before KYC submission. Partner onboarding gains a
  Screens section with the setup design.

## 2026-10-25 — Organization stores its own email

- ORG-013: the organization's registered email is now stored on the organization, copied from the
  creating partner's verified email at signup, so future members of an organization can have their
  own emails. Partner onboarding implementation status and the Organization entity updated.

## 2026-10-25 — Partners log in by email only

- ADR 0005 (amends 0004): the partner portal accepts only an email for login and signup, because the
  email domain is how a partner is tied to their organization. A partner may still add a mobile
  number for notices.
- AUTH-023 added (Live). AUTH-013 narrowed to the investor portal; its partner part deprecated.
  AUTH-001, 015, 019, ORG-013, the Partner user entity and the screens and implementation status
  tables updated. OQ-009 opened (free email providers).

## 2026-10-24 — Verification cases and documents

- ORG-014 (Live, API): a new KYC record gets one `PENDING` verification case and document per
  required document, configured per user type. Data model gains Verification case and
  Verification document; partner onboarding flow and implementation status updated.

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
