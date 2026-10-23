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
| **Investor user** | An account on the Investor portal | phone number, email, first/last name, KYC status, account status | Live |
| **Partner user** | An account on the Partner portal | phone number, email, first/last name, account status | In development |
| **Organization** | The legal entity a partner acts for | legal name, display name, type, email, CIN / LLPIN / GSTIN, address, website | In development |
| **KYC** | Verification record for an organization (now) or an individual (later) | verification type, status, rejection reason | In development |
| **Film proposal** | A film project submitted for funding | see [Film proposals](features/film-proposals.md) | Planned |
| **Investment** | An investor's commitment to a proposal | see [Investor discovery & investment](features/investor-discovery-and-investment.md) | Planned |

## 2. Lifecycles

### 2.1 Account status (investor and partner users)

| Status | Meaning | Can log in? |
| --- | --- | --- |
| `active` | Normal account | Yes |
| `suspended` | Blocked by FilmXFund | No |
| `deleted` | Closed | No |

Account status controls **access**. It is separate from KYC, which controls **what the user may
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
| `REQUIRES_ACTION` | Review found something missing or wrong; the partner must update and resubmit. | Operations |
| `VERIFIED` | Verification passed. | Operations |
| `REJECTED` | Verification failed. `rejected_reason` explains why. | Operations |

### 2.3 Organization status

`DRAFT` · `PENDING` · `ACTIVE` · `INACTIVE` · `SUSPENDED`. Transition rules are not yet defined —
see [OQ-005](open-questions.md).

### 2.4 Film proposal status (planned)

`Draft → Submitted → Under review → (Changes requested) → Approved → Fundraising → Funded | Closed`,
with `Rejected` as a terminal state. Defined in [Film proposals](features/film-proposals.md).

## 3. Known inconsistencies (to resolve)

| Area | Issue | Tracked in |
| --- | --- | --- |
| KYC vocabulary | Investor accounts use `not_started / in_progress / under_review / verified / rejected`; the KYC table uses `PENDING / SUBMITTED / REQUIRES_ACTION / VERIFIED / REJECTED`. One vocabulary should be chosen. | [OQ-003](open-questions.md) |
| Partner user | Model is mid-change: no phone/name columns yet, `status` has a unique index, defaults differ from the investor model. | [ORG implementation status](features/partner-onboarding.md#7-implementation-status) |
| Organization identifiers | CIN, LLPIN and GSTIN are required and unique, but an organization has at most one of CIN/LLPIN, and individuals have neither. | [OQ-002](open-questions.md) |
