# Data model

**Status:** Current · **Last reviewed:** 2026-10-23

The product-level entities, how they relate, and the lifecycle of each status field. Column-level
detail lives in `backend/internal/user/models/`.

## 1. Entities

```
investor_users ──(planned)── kyc (INDIVIDUAL)
investor_users ──(planned)── investments ──── film_proposals

partner_users ──1:1── organizations ──1:1── kyc (ORGANIZATION)
                         │
                         └──1:N── film_proposals (planned)
```

| Entity | Purpose | Key fields | Status |
| --- | --- | --- | --- |
| **Investor user** | An account on the Investor portal | verified phone number and/or verified email (at least one), first/last name, KYC status, account status | Live |
| **Partner user** | An account on the Partner portal | verified email (always; the login identifier), optional verified phone number, account status | In development |
| **Organization** | The legal entity a partner acts for | legal name, display name, type, CIN / LLPIN / GSTIN, address, website (all collected during KYC); registered email (copied from the creating partner's verified email at signup; later members keep their own emails) | In development |
| **KYC** | Verification record for an organization (now) or an individual (later) | verification type, status, rejection reason | In development |
| **Verification case** | One check within a KYC; today one per required document | KYC, document type, status, rejection reason, verified by | In development |
| **Verification document** | The file submitted for one case (exactly one per case) | case, document type, file link (empty until uploaded), status, rejection reason, verified by | In development |
| **Film proposal** | A film project submitted for funding | see [Film proposals](features/film-proposals.md) | Planned |
| **Investment** | An investor's commitment to a proposal | see [Investor discovery & investment](features/investor-discovery-and-investment.md) | Planned |

## 2. Lifecycles

### 2.1 Account status (investor and partner users)

| Status | Meaning | Can log in? |
| --- | --- | --- |
| `active` | Normal account | Yes |
| `suspended` | Blocked by FilmXFund | No |
| `deleted` | Closed | No |

Account status controls **access**, and is set only by the system or operations (AUTH-021). New
accounts start `active`. It is separate from KYC, which controls **what the user may
do** (for example, submit a proposal or invest). A partner awaiting verification must still be able
to log in to provide documents.

### 2.2 KYC status

Applies to organizations now and to investors later ([ADR 0003](decisions/0003-partner-organization-kyc-first.md)).

```
PENDING ──submit──▶ SUBMITTED ──▶ VERIFIED
                        │
                        ├──▶ REQUIRES_ACTION ──resubmit──▶ SUBMITTED
                        │
                        └──▶ REJECTED (with reason)
```

| Status | Meaning | Set by |
| --- | --- | --- |
| `PENDING` | Record created; the partner has not submitted verification details yet. Initial state. | System, when the organization is created |
| `SUBMITTED` | The partner has submitted details/documents; awaiting review. | Partner action |
| `REQUIRES_ACTION` | Review found something missing or wrong; the partner must update and resubmit. | Computed: any case `REJECTED` or `REQUIRES_ACTION` (ORG-018) |
| `VERIFIED` | Verification passed. | Computed: every case `VERIFIED` (ORG-018) |
| `REJECTED` | Verification failed. `rejected_reason` explains why. | Operations |

### 2.3 Verification case and document status

`PENDING` (created, awaiting review) → `VERIFIED` · `REJECTED` · `REQUIRES_ACTION`, each with
who decided and, unless `VERIFIED`, a reason. Operations (later, a verification provider) decide on
a **document**; its case always takes the same status, and the KYC status is recomputed from its
cases (ORG-018, [ADR 0006](decisions/0006-document-review-rolls-up-to-kyc.md)).

### 2.4 Organization status

`DRAFT` · `PENDING` · `ACTIVE` · `INACTIVE` · `SUSPENDED`. Transition rules are not yet defined —
see [OQ-005](open-questions.md).

### 2.5 Film proposal status (planned)

`Draft → Submitted → Under review → (Changes requested) → Approved → Fundraising → Funded | Closed`,
with `Rejected` as a terminal state. Defined in [Film proposals](features/film-proposals.md).

### 2.6 Contacts

A phone number or email is stored on a user only after it is verified with a one-time code
([ADR 0004](decisions/0004-verified-contacts-and-primary-identifier-per-portal.md)). Each is unique
within its portal and may be absent, but every user has at least one.

## 3. Known inconsistencies (to resolve)

| Area | Issue | Tracked in |
| --- | --- | --- |
| KYC vocabulary | Investor accounts use `not_started / in_progress / under_review / verified / rejected`; the KYC table uses `PENDING / SUBMITTED / REQUIRES_ACTION / VERIFIED / REJECTED`. One vocabulary should be chosen. | [OQ-003](open-questions.md) |
| Organization identifiers | CIN, LLPIN and GSTIN are optional and unique when present; which are required per organization type is undecided. | [OQ-002](open-questions.md) |
