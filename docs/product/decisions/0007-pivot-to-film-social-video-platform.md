# 0007 — Pivot from film financing to a film and entertainment social video platform

| | |
| --- | --- |
| **Status** | Accepted |
| **Date** | 2026-12-02 |
| **Deciders** | Product team |
| **Supersedes** | [0003](0003-partner-organization-kyc-first.md) (organization KYC first) · [0006](0006-document-review-rolls-up-to-kyc.md) (document review rolls up to KYC) |

## Context

FilmXFund was designed as a film-financing marketplace: partners raised money for films and
investors received a share of the films' profits. Collecting money from the public in exchange for
a share of profits carries significant regulatory complexity in India, and the product could not
launch without resolving it.

The [product blueprint](../filmera_product_blueprint.md) sets out a different business: a social and
professional platform for the film and entertainment industry, where talent is discovered, creators
build an audience, and professionals collaborate.

## Decision

1. **The product is Filmera** (working name, not final): a social video platform focused on film
   and entertainment, combining social networking, video publishing and professional identity.
2. **Profit-sharing investment is dropped.** There are no investors, film proposals for funding,
   fundraising or investments. Nothing in the product offers equity, profit sharing, box-office
   returns or repayment.
3. **Partner organizations and organization KYC are deprecated entirely.** Organizations, KYC
   records, verification cases and verification documents are not part of the new product.
4. **V1 is a social video platform** (blueprint Phase 1): accounts and profiles, creator
   applications reviewed by the platform team, video upload and playback, social engagement, a
   simple feed and search, and an admin panel.
5. **Monetisation and campaigns come later and in order**: creator monetisation (Phase 3),
   platform membership (Phase 4), events (Phase 5) and reward-based crowdfunding with non-financial
   rewards only (Phase 6), each after legal and tax advice.

## Consequences

- The features *Partner onboarding*, *Film proposals* and *Investor discovery & investment*, and
  the requirement areas `ORG`, `PROP` and `INV`, are Deprecated. Their IDs are never reused.
- New requirement areas start for profiles, creators, videos, social engagement, feed and
  administration. Their requirements are Proposed until the V1 PRD is signed off (blueprint §15).
- Code built for the old model (partner organizations, KYC, the document review API, the
  investor/partner split) no longer matches the product. What to remove, keep or migrate is
  open (OQ-014).
- Approval to publish as a creator and identity verification are separate concepts (blueprint
  §3.4). Identity verification is not designed yet (OQ-016).
