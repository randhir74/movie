# 0009 — Delivery milestones, professionals as creators, and a free launch

| | |
| --- | --- |
| **Status** | Accepted in part (point 3 superseded by [0010](0010-creator-signup-and-milestone-1-scope.md)) |
| **Date** | 2026-12-02 |
| **Deciders** | Product owner |

## Context

The product goal is clearer than the blueprint's phases: Filmera brings Instagram-style social
features, YouTube-style video and LinkedIn-style professional profiles to people who work in, or
want a career in, film and entertainment. Directors and other professionals should be able to find
creators by category (acting, dancing, comedy, storytelling and others) and contact them for work.
Later, creators can post content that only their subscribers see.

Building all of this at once is too much for a small team. It needs an order where each step is
usable on its own and the next step builds on it.

## Decision

1. **Seven delivery milestones, built in order.** Each is finished end to end (API, UI, tests and
   spec) before the next starts. A private beta opens after milestone 4.

   | # | Milestone | Specs |
   | --- | --- | --- |
   | 1 | Accounts and profiles | [Authentication](../features/authentication.md), [Profiles](../features/profiles.md) |
   | 2 | Creator application and basic admin | [Creator onboarding](../features/creator-onboarding.md), [Administration](../features/administration-and-moderation.md) |
   | 3 | Posting videos | [Videos](../features/videos.md) |
   | 4 | Social engagement and feed (**private beta**) | [Social engagement](../features/social-engagement.md), [Feed and search](../features/feed-and-search.md) |
   | 5 | Professional profile and talent discovery | [Talent discovery](../features/talent-discovery.md) |
   | 6 | Messaging | [Messaging](../features/messaging.md) |
   | 7 | Subscriber-only content | Not specified yet |

2. **No separate professional account type.** A director, casting director or producer is a
   creator whose category says so. There is one account type, with creator privileges granted by
   approval ([ADR 0008](0008-one-app-and-admin-panel.md)).
3. **Content is modelled as posts with a media type.** At launch every post is a video; photo
   posts can be added later without a new content model.
4. **Everything is free at launch.** Subscriber-only content comes in milestone 7, free first.
   Paid subscriptions need their own decision (payments, tax, payouts) and legal advice.
5. **Messaging comes after talent discovery and is real-time**, delivered over WebSockets.
6. **Creator approval is a manual review** by the platform team of the applicant's work samples and
   social media handles.

## Consequences

- Hiring, the main difference from general social apps, arrives straight after the social launch
  instead of with monetisation.
- Until messaging ships, an opportunity inquiry needs another way for the two sides to talk
  ([OQ-024](../open-questions.md)).
- WebSockets keep connections open on the API servers. With more than one server instance, messages
  must be passed between instances (for example through Redis, which the backend already uses).
- Manual review limits how fast creators can be approved; the queue and turnaround are tracked
  (application turnaround in the [overview](../overview.md)).
- Who may send opportunity inquiries is open ([OQ-023](../open-questions.md)).
