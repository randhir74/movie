# 0003 — Organization KYC for partners first

| | |
| --- | --- |
| **Status** | Superseded by [0007](0007-pivot-to-film-social-video-platform.md) |
| **Date** | 2026-10-23 |
| **Deciders** | Product team |

## Context

Investors need confidence that a project is presented by a real, accountable entity. Partners raise
money on behalf of a production company or similar legal entity, so that entity must be verified.
Investors will also need KYC before investing, but investment is not in the current release.

## Decision

- Every partner user has an **organization**. When it is created, a **KYC record** is created for it
  with verification type `ORGANIZATION` and status **`PENDING`**.
- **Investor KYC is deferred.** It will reuse the same KYC record and statuses with verification
  type `INDIVIDUAL`.
- KYC status gates *actions* (such as fundraising), not *access*: a partner with pending KYC can log
  in and keep working.

## Consequences

- One KYC model and one review process for both portals.
- Partner onboarding must explain clearly what is pending and why some actions are locked.
- The two KYC status vocabularies currently in the code must be unified
  ([OQ-003](../open-questions.md)).
