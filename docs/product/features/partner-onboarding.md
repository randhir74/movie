# Partner onboarding: organization & KYC

| | |
| --- | --- |
| **Status** | In development |
| **Portal** | Partner |
| **Last reviewed** | 2026-10-23 |
| **Related** | [Authentication](authentication.md) · [Data model](../data-model.md) · [ADR 0003](../decisions/0003-partner-organization-kyc-first.md) |

## 1. Overview

Partners propose films on behalf of an **organization** — a production company or another legal
entity. Every partner user therefore has an organization, and every organization has a **KYC
record** that tracks FilmXFund's verification of it.

When a partner signs up, the organization is created and its KYC record starts in **`PENDING`**.
The partner can use the portal straight away, but actions that need a verified organization (such
as raising funds) stay locked until KYC reaches `VERIFIED`.

KYC for investors will follow the same model in a later release; it is not part of this release.

## 2. User stories

- As a **partner**, I want to register my production company once, so every film I propose is
  linked to it.
- As a **partner**, I want to see my organization's verification status and exactly what is still
  needed, so I know why something is locked and how to unlock it.
- As **operations**, I want to correct an organization's details when a partner reports a mistake.

## 3. Flow

```
Partner signup ─▶ Organization created ─▶ KYC record created (PENDING)
                                                    │
                    Partner adds verification details / documents (planned)
                                                    ▼
                                              SUBMITTED ─▶ VERIFIED
                                                    │
                                                    ├─▶ REQUIRES_ACTION ─▶ partner fixes ─▶ SUBMITTED
                                                    └─▶ REJECTED (reason shown to partner)
```

## 4. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| ORG-001 | Completing partner signup creates exactly **one organization** owned by that partner user. | In development |
| ORG-002 | Creating an organization creates its **KYC record** with verification type `ORGANIZATION` and status **`PENDING`**, in the same transaction — an organization never exists without its KYC record. | In development (service exists; not yet triggered by signup) |
| ORG-003 | An organization records: legal name, display name, organization type, email, address, website, and the registration identifiers that apply to its type (CIN, LLPIN, GSTIN). | In development |
| ORG-004 | Organization types: Individual, Private Limited, LLP, Partnership, Public Limited, Others. | Live (API validation) |
| ORG-005 | CIN, LLPIN and GSTIN are stored upper-case; the organization email is stored lower-case. | Live (on-call update) |
| ORG-006 | Operations can correct an organization's details through the on-call API (partial update; required fields cannot be blanked). | Live |
| ORG-007 | The partner portal shows the organization's KYC status everywhere it matters, with the next step for the partner. | Planned |
| ORG-008 | Partners submit verification details/documents, moving KYC from `PENDING` (or `REQUIRES_ACTION`) to `SUBMITTED`. | Planned |
| ORG-009 | Operations move KYC to `VERIFIED`, `REQUIRES_ACTION` or `REJECTED`; `REJECTED` and `REQUIRES_ACTION` always include a reason shown to the partner. | Planned |
| ORG-010 | A partner with KYC not yet `VERIFIED` can still log in, edit drafts and provide documents. Only fundraising requires `VERIFIED` (see [Film proposals](film-proposals.md)). | Proposed |
| ORG-011 | Investor KYC (verification type `INDIVIDUAL`) uses the same KYC record and statuses. | Planned (later release) |

## 5. Business rules

- **Account status ≠ KYC status.** A partner whose organization is not yet verified keeps an
  `active` account; KYC gates actions, not login.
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
| Organization + PENDING KYC creation | `OrganizationService.CreateOrganization` creates both in one transaction, but no endpoint or signup step calls it yet. |
| Partner signup | `POST /api/partner/user` currently stores `org_name` and `email` on the partner user only. |
| Database | `organizations` is migrated; the `kyc` table is **not** included in `AutoMigrate`. |
| Partner user model | Being reworked (uncommitted changes). Needs phone number, email, first/last name and account status like investors; `status` currently has a unique index and defaults to `pending`, which would block login. |
| Organization identifiers | CIN, LLPIN and GSTIN are all `NOT NULL` and unique, so a second organization without one of them would fail. See [OQ-002](../open-questions.md). |
| On-call update | Live. |
