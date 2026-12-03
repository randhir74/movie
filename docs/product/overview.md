# Product overview

**Status:** Current · **Last reviewed:** 2026-12-02

> **Filmera** is a working name, not final. The name, domain, social handles and trademark
> availability have not been checked ([OQ-020](open-questions.md)).

## 1. Summary

Filmera is a social and professional platform for the film and entertainment industry. It brings
together three familiar experiences, focused on cinema rather than copying general platforms:

| Experience | What it gives Filmera |
| --- | --- |
| Social networking | Profiles, followers, likes, comments and sharing |
| Video publishing | Creator channels, short and long-form video |
| Professional identity | Portfolios, credits, collaboration and opportunities |

The product is **one app** for everyone, plus an **internal admin panel** for the platform team
([ADR 0008](decisions/0008-one-app-and-admin-panel.md)). Anyone can register and watch; publishing is
open to **approved creators**.

This replaces the earlier film-financing marketplace (FilmXFund); see
[ADR 0007](decisions/0007-pivot-to-film-social-video-platform.md). The full vision, phases and
reasoning are in the [product blueprint](filmera_product_blueprint.md).

### Long-term vision

A digital ecosystem where film talent is discovered, creators build their identity, professionals
collaborate, and audiences engage with the entertainment industry.

## 2. Problem

- **Emerging film talent** (actors, filmmakers, cinematographers, writers) has no place built
  around their craft to showcase work and be discovered without an existing large audience.
- **Filmmakers and production houses** lack a focused way to find talent and collaborators by
  watching their actual work.
- **Film enthusiasts** have no single home for short films, behind-the-scenes content, interviews
  and the people who make them.

The first problem to solve (blueprint §14):

> Can an emerging film or entertainment creator join the platform, showcase their talent, get
> discovered, and build an audience?

## 3. Users

| Persona | Goals | Key needs |
| --- | --- | --- |
| **Viewer** — a film and entertainment enthusiast, a fan, a student of acting or filmmaking | Watch and discover film content and new talent | Good feed and search; follow creators; like, comment, save, share |
| **Creator** — an approved actor, director, cinematographer, writer, editor, theatre artist or other professional | Publish work, build a portfolio and an audience | Simple application; good creator profile; reliable upload; basic engagement statistics |
| **Professional** — a director, casting director, producer or other hirer. A creator whose category says so, not a separate account type ([ADR 0009](decisions/0009-delivery-milestones-and-professional-model.md)) | Find and hire talent | Talent search by category and city; portfolios with showreels and credits; a safe way to make contact |
| **Platform team** — Filmera staff using the admin panel | Keep content relevant and safe | Review creator applications and reports; remove content; suspend accounts |

A creator is also a viewer: one person, one account. Launch categories include acting, dancing,
comedy and storytelling, plus professional categories such as director and casting director; the
full list is open ([OQ-012](open-questions.md)). The blueprint also lists actors, directors, cinematographers, screenwriters,
theatre artists, video creators, producers, editors, casting directors, musicians, choreographers
and makeup artists.

## 4. Product principles

1. **Film-focused.** Content and people are organised around cinema, filmmaking and
   entertainment, not general social media.
2. **Talent over follower count.** Creator approval never requires a follower threshold; a strong
   portfolio matters more than an existing audience. Discovery gives new creators a fair chance.
3. **Approval is not verification.** Being approved to publish is separate from identity
   verification. A verified badge never just means "has creator privileges".
4. **Separate concepts stay separate.** A video's duration, content type and access level are
   independent; creator memberships and platform memberships are separate products.
5. **No invented claims.** The product never states regulatory approvals, certifications,
   partnerships, celebrity participation or security guarantees Filmera does not have.
6. **No financial returns.** Nothing offers equity, profit sharing, box-office returns or
   repayment. Future campaigns offer defined, non-financial rewards only.
7. **Value before monetisation.** Creators and returning viewers come first; paid features follow
   once there is real engagement.

## 5. Roadmap

Each phase should create value on its own. Phases after V1 are direction, not commitments.

### 5.1 Delivery milestones

Work is delivered in seven milestones, in order; each is finished end to end before the next
starts ([ADR 0009](decisions/0009-delivery-milestones-and-professional-model.md)).

| # | Milestone | Phase |
| --- | --- | --- |
| 1 | Creator signup and profiles — **in progress** ([ADR 0010](decisions/0010-creator-signup-and-milestone-1-scope.md)) | 1 (V1) |
| 2 | Creator application and basic admin | 1 (V1) |
| 3 | Posting photos and videos | 1 (V1) |
| 4 | Social engagement and feed — **private beta** | 1 (V1) |
| 5 | Professional profile and [talent discovery](features/talent-discovery.md) | 2 |
| 6 | [Messaging](features/messaging.md), real time | 2 |
| 7 | Subscriber-only content, free first | 3 |

Everything is free at launch. Paid subscriptions need their own decision.

### 5.2 Phases

| Phase | Goal | Status |
| --- | --- | --- |
| 0 — Foundation and validation | Final name, user journeys, creator categories, approval and moderation rules, conversations with 20–30 potential creators | Proposed |
| 1 — Social video platform (**V1**) | Viewers discover and watch; approved creators publish; admin reviews | Proposed (V1 PRD pending) |
| 2 — Creator and professional ecosystem | Professional profiles, talent search and opportunity inquiries (milestone 5); messaging (milestone 6); later casting calls | Proposed |
| 3 — Creator monetisation | Subscriber-only content, free first (milestone 7); paid subscriptions and payouts later | Proposed |
| 4 — Platform-wide membership | Curated platform subscription, separate from creator memberships | Proposed |
| 5 — Events and fan experiences | Q&As, screenings, workshops, meet-and-greets | Proposed |
| 6 — Film campaigns (reward crowdfunding) | Audiences support independent films for non-financial rewards | Proposed |
| 7 — Scale and expansion | Personalised recommendations, advertising, regional and international communities | Proposed |

## 6. V1 scope

Proposed until the V1 PRD is signed off. Requirements are in the feature specs:

| Area | Includes | Spec |
| --- | --- | --- |
| Accounts | Registration and login (one-time code), profile management | [Authentication](features/authentication.md), [Profiles](features/profiles.md) |
| Creator onboarding | Creator application, admin approval and rejection, creator profile | [Creator onboarding](features/creator-onboarding.md) |
| Video platform | Direct upload, processing and playback, metadata and thumbnails, publish and unpublish | [Videos](features/videos.md) |
| Social features | Follow, like, comment, save, share, report | [Social engagement](features/social-engagement.md) |
| Discovery | Home feed, search for creators and videos | [Feed and search](features/feed-and-search.md) |
| Administration | Admin panel, creator applications, reports, content removal, account suspension | [Administration and moderation](features/administration-and-moderation.md) |

### Out of scope for V1

Paid memberships · creator payouts · talent search and opportunity inquiries (milestone 5) ·
messaging (milestone 6) · subscriber-only content (milestone 7) · casting marketplace · film crowdfunding · celebrity events ·
complex AI recommendations · merchandise · advertising infrastructure.

## 7. Success measures (proposed)

Treat targets as experiments, not benchmarks. An initial validation target is 20–30 active
creators and 1,000 users (blueprint §8).

| Measure | Definition |
| --- | --- |
| Creator activation | % of approved creators who publish at least one video within 14 days of approval |
| Creator retention | % of creators who publish again within 30 days of their first video |
| Viewer return rate | % of new viewers who return on at least 3 separate days in their first 30 days |
| Discovery depth | Average number of videos watched and creators followed per active viewer per week |
| Application turnaround | Median time from creator application to decision |

## 8. Key risks

| Risk | Response |
| --- | --- |
| Chicken-and-egg: no creators without viewers, and vice versa | Acquire a small, relevant group of emerging creators first |
| Competition with free platforms | Differentiate on film focus, talent discovery and professional opportunities |
| Low content quality | Creator approval and moderation, without shutting out emerging talent |
| Video infrastructure cost | Use a video provider; track consumption and cost from day one |
| Premature monetisation | Grow supply, engagement and retention before paid features |

## 9. Legal considerations

Content rights, privacy, moderation, copyright complaints and, in later phases, payments,
subscriptions, tax, events and crowdfunding all need to be designed in progressively. Qualified
Indian legal and tax advice is required before introducing paid services, campaigns or events.

## 10. Related documents

- [System overview](system-overview.md) · [Data model](data-model.md) · [Glossary](glossary.md) ·
  [Product blueprint](filmera_product_blueprint.md)
