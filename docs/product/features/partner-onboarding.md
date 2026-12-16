# Partner onboarding: organization & KYC

| | |
| --- | --- |
| **Status** | Deprecated |
| **Portal** | Partner |
| **Last reviewed** | 2026-12-02 |
| **Related** | [Authentication](authentication.md) · [Data model](../data-model.md) · [ADR 0003](../decisions/0003-partner-organization-kyc-first.md) · [ADR 0004](../decisions/0004-verified-contacts-and-primary-identifier-per-portal.md) |

> **Deprecated 2026-12-02.** Filmera no longer has partner organizations or organization KYC
> ([ADR 0007](../decisions/0007-pivot-to-film-social-video-platform.md)). This spec is kept for
> history; its requirement IDs are never reused.
> The code it describes was removed on 2026-12-02.

## 1. Overview

Partners propose films on behalf of an **organization** — a production company or another legal
entity. Every partner user therefore has an organization, and every organization has a **KYC
record** that tracks FilmXFund's verification of it.

When a partner signs up, the organization is created and its KYC record starts in **`PENDING`**.
Signup asks for nothing except a verified email ([AUTH-023](authentication.md)). The organization starts with no
details, and the partner provides them as part of KYC, when they choose to. Missing organization
details or a pending KYC never block the partner from using the portal. What fundraising will
require is defined with that feature.

The organization's registered email is copied at signup from the verified email of the partner who
creates it ([ADR 0004](../decisions/0004-verified-contacts-and-primary-identifier-per-portal.md),
[ADR 0005](../decisions/0005-partner-login-by-email-only.md)). It is stored on the organization
itself, so people added to the organization later can have their own, different emails.

KYC for investors will follow the same model in a later release; it is not part of this release.

## 2. User stories

- As a **partner**, I want to register my production company once, so every film I propose is
  linked to it.
- As a **partner**, I want to see my organization's verification status and exactly what is still
  needed, so I know why something is locked and how to unlock it.
- As a **new partner**, I want to add my company's details right after signing up while I have
  them to hand, or skip that and look around first.
- As **operations**, I want to correct an organization's details when a partner reports a mistake.

## 3. Flow

```
First code verified ─▶ Partner account ─▶ Organization (no details yet) ─▶ KYC record (PENDING)
                                                                              └─▶ one case + document per required document (PENDING)
                                                    │
                              Organization setup (first login only, ORG-015)
                              ├─▶ Save and continue: details saved, KYC stays PENDING ─▶ dashboard
                              └─▶ Skip for now: nothing saved ─▶ dashboard shows a reminder (ORG-016)
                                                    │
               Partner reviews details + uploads documents as part of KYC (planned)
                                                    ▼
                                              SUBMITTED ─▶ VERIFIED
                                                    │
                                                    ├─▶ REQUIRES_ACTION ─▶ partner fixes ─▶ SUBMITTED
                                                    └─▶ REJECTED (reason shown to partner)
```

## 4. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| ORG-001 | Creating a partner account (the first verified code on the partner portal) creates exactly **one organization** owned by that partner user. | Deprecated |
| ORG-002 | Creating an organization creates its **KYC record** with verification type `ORGANIZATION` and status **`PENDING`**, in the same transaction — an organization never exists without its KYC record. | Deprecated |
| ORG-003 | An organization records: legal name, display name, organization type, address, website, and the registration identifiers that apply to its type (CIN, LLPIN, GSTIN). The partner can enter them in organization setup (ORG-015) and submits them with KYC (ORG-012); none is required to create the organization. | Deprecated |
| ORG-004 | Organization types: Individual, Private Limited, LLP, Partnership, Public Limited, Others. | Deprecated |
| ORG-005 | CIN, LLPIN and GSTIN are stored upper-case; the organization email is stored lower-case. | Deprecated |
| ORG-006 | Operations can correct an organization's details through the on-call API (partial update; required fields cannot be blanked). | Deprecated |
| ORG-007 | The partner portal shows the organization's KYC status everywhere it matters, with the next step for the partner. | Deprecated |
| ORG-008 | Partners submit verification details/documents, moving KYC from `PENDING` (or `REQUIRES_ACTION`) to `SUBMITTED`. | Deprecated |
| ORG-009 | Operations move KYC to `VERIFIED`, `REQUIRES_ACTION` or `REJECTED`; `REJECTED` and `REQUIRES_ACTION` always include a reason shown to the partner. | Deprecated |
| ORG-010 | Missing organization details or a KYC that is not `VERIFIED` never block the partner from logging in or using the portal. Requirements for fundraising are defined with that feature. | Deprecated |
| ORG-011 | Investor KYC (verification type `INDIVIDUAL`) uses the same KYC record and statuses. | Deprecated |
| ORG-012 | Organization details (ORG-003) are reviewed and submitted with the KYC documents (ORG-008). They are never required at signup; the partner may enter them earlier (ORG-015). | Deprecated |
| ORG-013 | The organization's registered email is copied at signup from the creating partner's verified email; it is not entered separately. It is stored on the organization and unique across organizations. Partners sign up by email only ([AUTH-023](authentication.md)), so every organization has one from the start. | Deprecated |
| ORG-015 | After their **first** login, a partner is offered **organization setup**: legal name, display name, type, the registration number for that type, GSTIN, registered address and website. Every field is optional, and **Skip for now** leaves without saving. Saving sends only what changed and does not change the KYC status. The same screen is reachable later from the dashboard. | Deprecated |
| ORG-016 | Until an organization has a legal name and type, the partner dashboard shows a reminder card linking to organization setup. It never blocks anything (ORG-010). | Deprecated |
| ORG-017 | The registration number asked for depends on the organization type: **CIN** for private and public limited companies, **LLPIN** for LLPs, none for partnerships, sole proprietors and others. **GSTIN** is optional for every type. Formats are checked in the app and the API: CIN `U12345MH2020PTC123456`, LLPIN `AAB-1234`, GSTIN `27ABCDE1234F1Z5`. A value already used by another organization is refused on that field. | Deprecated |
| ORG-018 | Operations review **one document at a time**: `VERIFIED`, `REJECTED` or `REQUIRES_ACTION`, with who decided and a reason unless verified. The document's case takes the same status. The KYC is then recomputed from all its cases: any case `REJECTED` or `REQUIRES_ACTION` → KYC `REQUIRES_ACTION`; every case `VERIFIED` → KYC `VERIFIED`; otherwise it stays in progress (a KYC that was `VERIFIED` or `REQUIRES_ACTION` returns to `PENDING`). A `REJECTED` KYC is never changed by a document decision. All in one transaction. Decisions from a verification provider (for example Decentro) will use the same path ([ADR 0006](../decisions/0006-document-review-rolls-up-to-kyc.md)). | Deprecated |
| ORG-014 | Creating a KYC record also creates one **verification case** per required document, each with one **verification document** awaiting upload, all `PENDING` and in the same transaction. The required documents are configured per user type; for organizations: certificate of incorporation, memorandum of association, organization PAN, GST verification. | Deprecated |

## 5. Business rules

- **Account status ≠ KYC status.** A partner whose organization is not yet verified keeps an
  `active` account; KYC gates actions, not login.
- **Ask when it's needed.** Organization details are asked for during KYC, not at signup, so a
  new partner can explore before committing paperwork.
- **Which identifiers are required depends on organization type** (proposed — see
  [OQ-002](../open-questions.md)): CIN for companies, LLPIN for LLPs, GSTIN where registered;
  none of these for an individual.
- **Never imply verification that has not happened.** Badges such as "Verified" appear only when
  KYC is `VERIFIED`.

## 6. Screens

### 6.1 Organization setup (`/onboarding`)

A focused page with no app navigation: logo on the left of the top bar, **Skip for now** on the
right, so leaving is always in reach.

```
FilmXFund                                                         Skip for now
──────────────────────────────────────────────────────────────────────────────
✓ studio@lanternpictures.in verified          (positive badge)
Set up your organization                      (DM Serif Display, h1)
Tell us about the company behind your films. It takes about two minutes …
──────────────────────────────────────────────────────────────────────────────
About your organization        Legal name           [                      ]
The basics about the …         Display name         [                      ]
                               Organization type    (•) Private limited  ( ) Public limited  ( ) LLP
                                                    ( ) Partnership      ( ) Sole proprietor ( ) Other
──────────────────────────────────────────────────────────────────────────────
Registration                   CIN | LLPIN (by type) [                      ]
Registration numbers help …    GSTIN                [                      ]
──────────────────────────────────────────────────────────────────────────────
Contact details                Registered email  🔒 studio@lanternpictures.in (read-only)
Where your organization …      Registered address  [                      ]
                               Website             [ lanternpictures.in    ]
──────────────────────────────────────────────────────────────────────────────
ⓘ Saving these details doesn't submit them for verification …
[ Skip for now ]                                              [ Save and continue → ]
```

| Element | Style |
| --- | --- |
| Page | Canvas `#111318`; content up to 960px wide (`max-w-settings`). Sections are divided by `#383D48` lines. On desktop each section has a label column (one third) and a field column (two thirds); on mobile they stack. |
| Text | Title in DM Serif Display; section titles `type-h4` in `#F3F0E8`; descriptions and hints in `#A8ADB8` / subtle grey. |
| Inputs | The standard fields: surface `#20232B`, border `#383D48`, gold border on focus, error colour `#B95C56` with the message under the field. Registration numbers are shown upper-case. |
| Organization type | Radio tiles in a 2-column (mobile) / 3-column grid. Unselected: surface background, muted text. Selected: gold border, gold tint background and a gold ring dot. |
| Registered email | Read-only, on the sunken background with a lock icon: it is the login email (ORG-013). |
| Actions | **Save and continue** is the only gold (primary) button. **Skip for now** is a ghost button, in the footer and the top bar. On mobile the primary button stacks above Skip. |
| Errors | Format problems show on the field. A taken CIN, LLPIN or GSTIN shows on that field. Other failures show a danger notice above the buttons. |

Both buttons continue to where the partner was headed before logging in, or the dashboard.

### 6.2 Dashboard reminder (ORG-016)

A card at the top of the dashboard: gold-tinted building icon, "Finish setting up your
organization", one line of explanation and a secondary **Add details** button.

## 7. On-call API (internal)

`PATCH /api/oncall/organization/:id` — partial update of an organization. Authenticated with a
static token in the `X-OnCall-Token` header (configured as `oncall.token`; if unset, all on-call
requests are refused). Every call is logged with method, path and client IP.

`PATCH /api/oncall/verification-documents/:id` — record a decision on one verification document
(ORG-018). Same token. Body:

```json
{ "status": "REJECTED", "rejected_reason": "PAN copy is blurred", "verified_by": "ops@filmxfund.in" }
```

`status` is `VERIFIED`, `REJECTED` or `REQUIRES_ACTION`; `rejected_reason` is required unless
`VERIFIED`. The response holds the `document`, its `verification_case` and the `kyc`, as they are
after the decision. Errors: 422 for an invalid decision or id, 404 for an unknown document. The
partner's signed-in sessions get the new KYC status straight away.

## 8. Implementation status

| Area | State |
| --- | --- |
| Organization + PENDING KYC creation | Live. Done in the partner login transaction (`PartnerAccountService`), so a partner never exists without both. |
| Organization details | All nullable. The partner fills them in through organization setup (`GET`/`PATCH /api/partner/organization`, ORG-015) or operations through the on-call API. |
| Organization setup UI | Live in `frontend/partner_portal` (`/onboarding`, dashboard reminder). New partners land there after their first verified code. |
| Organization email | Stored on the organization (`organizations.email`, unique), copied from the partner's login email in the signup transaction (ORG-013). The on-call API can't change it. Organizations created before this change have no email until backfilled. |
| Database | `partner_users`, `organizations`, `kyc`, `verification_cases` and `verification_documents` are migrated. Each organization and each investor has at most one KYC record; each case has exactly one document. |
| Required documents | Configured per user type in `kyc.documents` (backend `config/*.yml`); checked against the known document types at startup. Changing the list affects new KYC records only. |
| KYC review (ORG-018) | Live through the on-call API. Decisions are applied by `KYCHandler.ApplyDocumentDecision`, whatever their source, with the KYC row locked. Verifying a document doesn't yet require an uploaded file, since uploads don't exist yet. |
| KYC submission (ORG-007, 008) | Not started. |
| Organization identifiers | CIN, LLPIN and GSTIN are optional, format-checked and unique when present. The form asks for the one that fits the type (ORG-017); the API does not yet enforce which type needs which, pending [OQ-002](../open-questions.md). |
| On-call update | Live. |
