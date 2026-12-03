# 0010 — Creators sign up as creators; milestone 1 scope; photo and video posts

| | |
| --- | --- |
| **Status** | Accepted |
| **Date** | 2026-12-02 |
| **Deciders** | Product owner |
| **Supersedes** | Point 3 of [0009](0009-delivery-milestones-and-professional-model.md) (video-only posts at launch) |

## Context

Milestone 1 ([ADR 0009](0009-delivery-milestones-and-professional-model.md)) is "accounts and
profiles". The product owner described the creator journey in detail: a creator signs up with a
mobile number and a one-time code, sets up their profile on first login, waits for approval, and
then publishes photos and videos. Earlier specs had a user register first and apply for creator
privileges as a separate later step.

## Decision

1. **Milestone 1 is the only work in progress** until it is finished.
2. **A person can sign up directly as a creator.** Login is by **mobile number and one-time code**.
3. **On first login, the creator sets up their profile:** username, one or more creator
   categories, profile photo and bio. Completing it submits their creator application.
4. **A new creator waits until their profile is approved** before they can publish. Approval
   itself is built in milestone 2.
5. **A creator can hold several categories.**
6. **Posts are photos or videos (with audio)** from milestone 3. This replaces "video only at
   launch" in ADR 0009.
7. **Creators can message any user,** including viewers, when messaging ships (milestone 6).

## Consequences

- Profile setup and the creator application become one step for people who join as creators.
  Viewers applying later (CRE-001) still uses the separate application.
- Milestone 1 needs image storage for profile photos, the first media the platform stores.
- Milestone 3 now covers photo posts, which need image handling alongside the video provider.
- The investor naming left in the code must be replaced first (OQ-014).
