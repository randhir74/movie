# Partner onboarding: organization & KYC

| | |
| --- | --- |
| **Status** | In development |
| **Portal** | Partner |
| **Last reviewed** | 2026-10-23 |
| **Related** | [Authentication](authentication.md) · [Data model](../data-model.md) · [ADR 0003](../decisions/0003-partner-organization-kyc-first.md) · [ADR 0004](../decisions/0004-verified-contacts-and-primary-identifier-per-portal.md) |

## 1. Overview

Partners propose films on behalf of an **organization** — a production company or another legal
entity. Every partner user therefore has an organization, and every organization has a **KYC
record** that tracks FilmXFund's verification of it.

When a partner signs up, the organization is created and its KYC record starts in **`PENDING`**.
Signup asks for nothing except a verified email or mobile number. The organization starts with no
details, and the partner provides them as part of KYC, when they choose to. Missing organization
details or a pending KYC never block the partner from using the portal. What fundraising will
require is defined with that feature.

The organization's registered email is the partner's verified email
([ADR 0004](../decisions/0004-verified-contacts-and-primary-identifier-per-portal.md)).

KYC for investors will follow the same model in a later release; it is not part of this release.

## 2. User stories

- As a **partner**, I want to register my production company once, so every film I propose is
  linked to it.
- As a **partner**, I want to see my organization's verification status and exactly what is still
  needed, so I know why something is locked and how to unlock it.
- As **operations**, I want to correct an organization's details when a partner reports a mistake.

## 3. Flow

```
First code verified ─▶ Partner account ─▶ Organization (no details yet) ─▶ KYC record (PENDING)
                                                    │
               Partner adds organization details + documents as part of KYC (planned)
                                                    ▼
                                              SUBMITTED ─▶ VERIFIED
                                                    │
                                                    ├─▶ REQUIRES_ACTION ─▶ partner fixes ─▶ SUBMITTED
                                                    └─▶ REJECTED (reason shown to partner)
```

## 4. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| ORG-001 | Creating a partner account (the first verified code on the partner portal) creates exactly **one organization** owned by that partner user. | Live (API) |
| ORG-002 | Creating an organization creates its **KYC record** with verification type `ORGANIZATION` and status **`PENDING`**, in the same transaction — an organization never exists without its KYC record. | Live (API) |
| ORG-003 | An organization records: legal name, display name, organization type, address, website, and the registration identifiers that apply to its type (CIN, LLPIN, GSTIN). All of these are collected during KYC (ORG-012); none is required to create the organization. | Live (data model) · Collection: Planned |
| ORG-004 | Organization types: Individual, Private Limited, LLP, Partnership, Public Limited, Others. | Live (API validation) |
| ORG-005 | CIN, LLPIN and GSTIN are stored upper-case; the organization email is stored lower-case. | Live (on-call update) |
| ORG-006 | Operations can correct an organization's details through the on-call API (partial update; required fields cannot be blanked). | Live |
| ORG-007 | The partner portal shows the organization's KYC status everywhere it matters, with the next step for the partner. | Planned |
| ORG-008 | Partners submit verification details/documents, moving KYC from `PENDING` (or `REQUIRES_ACTION`) to `SUBMITTED`. | Planned |
| ORG-009 | Operations move KYC to `VERIFIED`, `REQUIRES_ACTION` or `REJECTED`; `REJECTED` and `REQUIRES_ACTION` always include a reason shown to the partner. | Planned |
| ORG-010 | Missing organization details or a KYC that is not `VERIFIED` never block the partner from logging in or using the portal. Requirements for fundraising are defined with that feature. | Planned |
| ORG-011 | Investor KYC (verification type `INDIVIDUAL`) uses the same KYC record and statuses. | Planned (later release) |
| ORG-012 | Organization details (ORG-003) are entered by the partner as part of KYC submission (ORG-008), never at signup. | Planned |
| ORG-013 | The organization's registered email is its partner's verified email; it is not entered separately. A partner who signed up with a mobile number has an organization without an email until they verify one ([AUTH-015](authentication.md)). | Live (API) |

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

## 6. On-call API (internal)

`PATCH /api/oncall/organization/:id` — partial update of an organization. Authenticated with a
static token in the `X-OnCall-Token` header (configured as `oncall.token`; if unset, all on-call
requests are refused). Every call is logged with method, path and client IP.

## 7. Implementation status

| Area | State |
| --- | --- |
| Organization + PENDING KYC creation | Live. Done in the partner login transaction (`PartnerAccountService`), so a partner never exists without both. |
| Organization details | All nullable; filled in later through KYC (not built) or by operations through the on-call API. |
| Organization email | Not stored on the organization; API responses show the partner's verified email (ORG-013). The on-call API can't change it. |
| Database | `partner_users`, `organizations` and `kyc` are migrated. Each organization and each investor has at most one KYC record. |
| KYC submission and review (ORG-007–009) | Not started. |
| Organization identifiers | CIN, LLPIN and GSTIN are optional and unique when present. Which ones each organization type needs is still [OQ-002](../open-questions.md). |
| On-call update | Live. |
