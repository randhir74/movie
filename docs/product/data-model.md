# Data model

**Status:** Current · **Last reviewed:** 2026-12-04

The product-level entities, how they relate, and the lifecycle of each status field. Users, creators,
their links and categories are built (milestone 1, API only); everything else in section 1 is
**Proposed**. Column-level detail lives in the backend models (`backend/internal/user/models`).

## 1. Entities (V1)

```
user ──0..1── creator ──N:M── category
  │              ├──1:N── creator_social_profile
  │              └──1:N── creator_work_link
  │
  ├──1:N── video ──1:N── comment
  │          │
  │          ├──N:M── likes, saves (by users)
  │          └──1:N── report
  │
  └──N:M── follows (user follows creator)
```

| Entity | Purpose | Key fields |
| --- | --- | --- |
| **User** (built) | One account per person; every user can watch and interact | verified phone number (E.164) and optional verified email, username (unique, lower-case), first name, last name (optional), bio, photo, account status |
| **Creator** (built) | A user's creator application and, once approved, their creator privileges. At most one per user; created when they apply, so becoming a creator never changes the user row | status (§2.2), review note, submitted at, reviewed at |
| **Category** (built) | A creator category, such as Acting. Kept in the database so the list can change without a release | slug, name, sort order, active |
| **Creator social profile** (built) | A link to one of the creator's social media profiles | platform (Instagram, YouTube, Facebook, X, LinkedIn, Other), link, position |
| **Creator work link** (built) | A link to a video of the creator's best work | link, optional title, thumbnail (YouTube), position |
| **Creator profile** (proposed) | The public creator page, once approved | showreel, published posts |
| **Post** | One published or draft piece of content. A post is a photo or a video ([ADR 0010](decisions/0010-creator-signup-and-milestone-1-scope.md)) | media type, creator, title, description, thumbnail, content type, language, duration (and its band), visibility, processing status, publication status, published at |
| **Follow** | A user following a creator | follower, creator, created at |
| **Like**, **Save** | A user's reaction / bookmark on a video | user, video, created at |
| **Comment** | A user's comment on a video | user, video, text, created at, removed |
| **Report** | A flag on a video or comment | reporter, target, reason, status, handled by |

### 1.1 After V1 (proposed)

| Entity | Purpose | Key fields |
| --- | --- | --- |
| **Professional details** | Part of the creator profile ([Talent discovery](features/talent-discovery.md)) | skills, languages, city, open to opportunities |
| **Credit** | A project the creator worked on | creator, project name, role, year |
| **Opportunity inquiry** | A request to work with a creator | sender, receiver, project title, role, description, location, dates, status (`SENT`, `ACCEPTED`, `DECLINED`) |
| **Conversation**, **Message** | One-to-one messaging ([Messaging](features/messaging.md)) | participants, status (request, accepted, declined); sender, text, sent at, read at |
| **Block** | A user blocking another | blocker, blocked, created at |

## 2. Lifecycles

### 2.1 Account status

| Status | Meaning | Can log in? |
| --- | --- | --- |
| `active` | Normal account | Yes |
| `suspended` | Blocked by the platform team | No |
| `deleted` | Closed | No |

Account status controls **access** and is set only by the system or the platform team (AUTH-021).
Creator privileges are separate: suspending an account blocks login; removing creator privileges
does not.

### 2.2 Creator application

```
SUBMITTED ──▶ APPROVED
    │
    ├──▶ CHANGES_REQUESTED ──resubmit──▶ SUBMITTED
    │
    └──▶ REJECTED (with reason)
```

| Status | Meaning | Set by |
| --- | --- | --- |
| `SUBMITTED` | Awaiting review | Applicant |
| `CHANGES_REQUESTED` | Returned for more information; the applicant edits and resubmits | Platform team |
| `APPROVED` | Creator privileges granted | Platform team |
| `REJECTED` | Not accepted; the reason is shown to the applicant | Platform team |
| `DEACTIVATED` | The creator went back to being a regular user (not built yet) | Creator |
| `REVOKED` | The platform team removed creator privileges (CRE-010, not built yet) | Platform team |

Whether and when a rejected user may apply again is open ([OQ-021](open-questions.md)).

### 2.3 Video post

A video post has two independent statuses.

**Processing** (reported by the video provider): `UPLOADING → PROCESSING → READY`, or `FAILED`.

**Publication** (set by the creator or the platform team):

```
DRAFT ──publish──▶ PUBLISHED ◀──publish── UNPUBLISHED
                       │                       ▲
                       └──────unpublish────────┘
            any state ──platform team──▶ REMOVED (with reason)
```

| Status | Meaning |
| --- | --- |
| `DRAFT` | Uploaded but never published; only the creator sees it |
| `PUBLISHED` | Visible according to its visibility |
| `UNPUBLISHED` | Hidden by the creator; can be published again |
| `REMOVED` | Taken down by the platform team; the creator cannot republish it |

A video can be published only when processing is `READY`. Whether publishing also waits for a
moderation check is open ([OQ-017](open-questions.md)).

### 2.4 Report

`OPEN → ACTIONED` (content removed or account action taken) or `OPEN → DISMISSED`.

## 3. Rules

- **Duration, content type and visibility are separate fields.** None is derived from another.
- **Contacts are stored only after verification** with a one-time code
  ([ADR 0004](decisions/0004-verified-contacts-and-primary-identifier-per-portal.md)). Each is unique
  and may be absent, but every user has at least one.
- **Creator approval is not identity verification.** Identity verification, when designed, gets its
  own record and status ([OQ-016](open-questions.md)).

## 4. In code today

| Table | Status |
| --- | --- |
| `users`, `creators`, `creator_social_profiles`, `creator_work_links`, `categories`, `creator_categories` | Built 2026-12-04 (milestone 1). Deleting a user deletes their creator data. |
| `investor_users` and the FilmXFund tables (`partner_users`, `organizations`, `kyc`, `verification_cases`, `verification_documents`) | Removed from the code; dropped from the local development database on 2026-12-04. |
