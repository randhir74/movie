# 0006 — Document decisions roll up to the case and the KYC, whoever makes them

| | |
| --- | --- |
| **Status** | Superseded by [0007](0007-pivot-to-film-social-video-platform.md) |
| **Date** | 2026-10-26 |
| **Deciders** | Product team |

## Context

A KYC record has one verification case per required document, and each case has one document
(ORG-014). Today operations check documents by hand. Later we expect to check some of them with a
verification provider such as Decentro. Either way, three statuses have to move together. Changing
them separately would let a KYC show `VERIFIED` while one of its documents is rejected.

## Decision

1. **Reviewing means deciding on one document.** A decision is a status (`VERIFIED`, `REJECTED` or
   `REQUIRES_ACTION`), who decided, and a reason unless the status is `VERIFIED`.
2. **The decision rolls up in one transaction.**
   - The document's case takes the same status (one document per case).
   - The KYC status is recomputed from all of its cases (ORG-018).
   - Nobody sets case or KYC statuses directly.
3. **Every source of decisions uses the same path.** The on-call API is the source today. A
   provider integration only has to turn the provider's result into a decision; the rollup rules
   don't change.
4. **`APPROVED` is renamed `VERIFIED`** for documents and cases, matching the KYC vocabulary.

## Consequences

- Adding Decentro means writing one adapter: it calls Decentro, or receives its webhook, and
  submits a decision with "decentro" as the decider.
- The rollup rules are written once and tested without a database.
- Decisions on documents of the same KYC are applied one at a time, because the KYC row is locked,
  so two documents verified at the same moment still leave the KYC `VERIFIED`.
- A whole-KYC `REJECTED` (verification failed outright) is not produced by the rollup. It needs its
  own operation when that is designed (OQ-010).
