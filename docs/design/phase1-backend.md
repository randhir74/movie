# Phase-1 backend — technical design

> Status: **Awaiting approval** · Author: Claude · Date: 2026-12-11 · Slug: `phase1-backend`
> Scope: the Phase-1 thin MVP loop — post → discover → casting call → self-tape → contact — plus manual
> verification and trust-&-safety basics. Parked features (Stories, cross-post, AI search, automated
> verification, messaging, BTS) are out.
> Stack (existing): Go + gin, GORM/Postgres, Redis (sessions + OTP), a pluggable storage interface.
> Reuses: `internal/user` (users, creators, categories), `appctx`, OTP/auth middleware, `common-pkg`
> (storage, errors, postgres, redis, crypto), `config.*` enums. New area prefix for IDs: shared across domains.

## 0. Delivery split (build Part A, then Part B)

This backend ships in **two parts** so we build step by step.

**Part A — Core content, identity & discovery** (the content/portfolio network; build first; stands alone)
- Domains: `user` (extend), `media`, `post`, `social`, `discovery`
- Tables: users (+ `city`, `open_to_opportunities`, `is_identity_verified`), `user_categories`, `user_languages`, `post`, `post_category`, `follow`, `post_like`, `comment`
- APIs: `POST/GET/DELETE /api/posts`, `GET /api/users/{username}`, `PUT /api/me/profile`, follow, likes, comments, `GET /api/discovery/talent`
- Slices (step by step): **A1** profile extension · **A2** media + posts · **A3** social (follow/like/comment) · **A4** discovery/search

**Part B — Hiring, Hirer, Safety & related** (the marketplace + trust; build after A; depends on A)
- Domains: `pro` (Verified Pro, manual), `hirer`, `casting`, `safety`, `admin`
- Tables: `creators` (Pro, repurposed), `pro_credential`, `hirer`, `casting_call`, `audition`, `report`, `block`
- APIs: pro/application, hirer/application, calls, auditions, me/auditions, reports, block, admin/*
- Slices: **B1** Verified Pro (apply + admin review) · **B2** Hirer (apply + verify) · **B3** casting calls · **B4** auditions + applicants/review · **B5** safety (report/block + audition visibility + minors)

**Placement notes (judgment calls — change if desired):**
- **Verified Pro is in Part B** (pairs with Hirer verification; value is the hiring layer). The `is_identity_verified` flag lives on `users` from Part A, so discovery can filter on it; a few users can be flagged manually meanwhile. Move Pro to Part A to make the badge live earlier.
- **Safety (report/block) is in Part B** per the agreed grouping. If Part A launches to real users before Part B, pull a **minimal** report/block into Part A for moderation.

Sections 2–8 below describe the full backend; each entity/endpoint belongs to Part A or Part B per the mapping above.

## 1. Use case

Back the Phase-1 product: everyone can post video work and build a creative profile; a verified hirer can
discover talent and post casting calls; talent apply with a private self-tape; the hirer reviews and
contacts. Verification (Verified Pro, Hirer) is **manual** (founder/admin) this phase. Trust & safety:
private auditions, consent, report/block.

**Functional (phase-1)**
1. A signed-in user (Author) posts a photo/video with craft tags; it processes then publishes.
2. A user has a creative profile: crafts, city, languages, bio, "open to opportunities", their posts.
3. Light social: follow/unfollow, like, comment on a published post.
4. Structured discovery: search/browse talent by craft, city, language, open-to-opportunities, verified.
5. A user applies for **Verified Pro** (referenced credentials); an admin approves/rejects (manual).
6. A user applies to become a **Hirer**; an admin verifies (manual). Only a verified hirer may hire.
7. A verified hirer posts a **casting call**; talent submit a **private self-tape** (one per call);
   the hirer reviews, shortlists/declines, and contacts shortlisted talent.
8. Report content/users; block a user. Auditions are visible only to the call's hirer.

**Non-functional**
- AuthZ by role (Author / Verified Pro / Hirer / Admin) via the session + guards.
- Media: upload + async processing via a provider (OQ-013 — Mux/Cloudflare/self); abstracted behind `media`.
- Audition privacy enforced at the **repository** layer, never only in the handler.
- Idempotent writes (follow, like, audition) via DB unique constraints.
- Manual verification = admin endpoints, not an automated pipeline (that's parked).

**Scope**
- In: the 8 requirements above. Out: Stories, cross-post, AI/semantic search, OAuth/AI/liveness
  verification, messaging, premium BTS, earned-Creator automation.

## 2. Data model

Reuse `users`, `creators` (repurposed as the Verified-Pro record), `categories`. Generalise
`creator_categories` → `user_categories` so any user can tag crafts.

### Structure blocks (`-` internal/unexported, `+` exported, `Type?` nullable)

```
class User (extend existing):
    - id: uuid
    - phoneNumber: string?        // E.164, verified
    - username: string?           // unique, lower-case
    - firstName: string?  - lastName: string?  - bio: string?  - photoKey: string?
    - city: string?               // NEW — for discovery
    - openToOpportunities: bool   // NEW — default false
    - isIdentityVerified: bool    // NEW — the plain checkmark (manual)
    - status: AccountStatus       // active | suspended | deleted
    + isActive() -> bool

class UserCategory:               // craft tags on a user (generalises creator_categories)
    - userId: uuid  - categoryId: uint        // PK(userId, categoryId)
class UserLanguage:
    - userId: uuid  - language: string         // PK(userId, language) — for search

class Post:                        // the portfolio content
    - id: uuid
    - authorUserId: uuid
    - mediaType: MediaType         // PHOTO | VIDEO
    - mediaKey: string  - thumbnailKey: string?  - durationSeconds: int?
    - caption: string?
    - processingStatus: ProcessingStatus   // UPLOADING | PROCESSING | READY | FAILED
    - publicationStatus: PublicationStatus // DRAFT | PUBLISHED | REMOVED
    - visibility: Visibility       // PUBLIC (phase-1)
    - publishedAt: timestamptz?  - createdAt  - updatedAt  - deletedAt: timestamptz?
    + isVisible() -> bool          // PUBLISHED && processing READY && deletedAt==null
class PostCategory:  - postId: uuid  - categoryId: uint    // craft tags on a post

class Follow:   - id: uuid  - followerUserId: uuid  - followeeUserId: uuid  - createdAt   // UNIQUE(follower,followee)
class PostLike: - userId: uuid  - postId: uuid  - createdAt                               // PK(userId,postId)
class Comment:  - id: uuid  - postId: uuid  - userId: uuid  - text: string  - createdAt  - removedAt: timestamptz?

class ProApplication (reuse `creators`):     // Verified Pro, manual review
    - userId: uuid                // PK (1:1 user)
    - status: ProStatus           // SUBMITTED | CHANGES_REQUESTED | APPROVED | REJECTED
    - reviewNote: string?  - submittedAt  - reviewedAt: timestamptz?
class ProCredential:              // referenced claim (title + role + link)
    - id: uuid  - userId: uuid  - title: string  - role: string  - referenceUrl: string  - createdAt

class Hirer:                       // separate verified role
    - userId: uuid                // PK (1:1 user)
    - orgName: string  - orgType: string?
    - status: HirerStatus         // PENDING | VERIFIED | REJECTED
    - evidenceNote: string?  - reviewNote: string?  - verifiedAt: timestamptz?  - createdAt
    + canHire() -> bool           // status == VERIFIED

class CastingCall:
    - id: uuid  - hirerUserId: uuid
    - categoryId: uint            // craft
    - title: string  - requirements: string?  - city: string?  - language: string?
    - isPaid: bool  - deadline: timestamptz?
    - status: CallStatus          // OPEN | CLOSED
    - createdAt  - updatedAt
class Audition:                    // the self-tape application — private to the call's hirer
    - id: uuid  - castingCallId: uuid  - talentUserId: uuid
    - mediaKey: string  - note: string?
    - status: AuditionStatus      // SUBMITTED | SHORTLISTED | DECLINED
    - createdAt  - updatedAt       // UNIQUE(castingCallId, talentUserId)

class Report:
    - id: uuid  - reporterUserId: uuid
    - targetType: ReportTarget    // POST | USER | COMMENT | AUDITION
    - targetId: uuid  - reason: ReportReason  - status: ReportStatus  // OPEN | ACTIONED | DISMISSED
    - createdAt
class Block:  - id: uuid  - blockerUserId: uuid  - blockedUserId: uuid  - createdAt   // UNIQUE(blocker,blocked)
```

### DB notes
- **Indexes:** `post(author_user_id, publication_status)`, `post(published_at)`; `post_category(category_id)`;
  `follow(followee_user_id)`; `casting_call(status, deadline)`, `casting_call(category_id, city)`;
  `audition(casting_call_id)`, unique `audition(casting_call_id, talent_user_id)`; `user(city)`,
  join indexes on `user_category(category_id)`, `user_language(language)`.
- **Constraints:** uniques above make follow/like/audition idempotent. FKs `ON DELETE CASCADE` from user.
- **Migrations:** new tables + the 3 new `users` columns + rename of the categories join; GORM automigrate
  plus a data migration for `creator_categories → user_categories`.
- **Enums** live in `config` (MediaType, ProcessingStatus, PublicationStatus, Visibility, ProStatus,
  HirerStatus, CallStatus, AuditionStatus, ReportTarget, ReportReason, ReportStatus).

## 3. Modules & key functions

New Go domains, laid out like `internal/user/` (`dto,models,repository,service,controller`): `post`,
`social`, `discovery`, `hirer`, `casting`, `safety`, `media`; Verified-Pro extends `user` (the `creators`
record); manual review via `internal/admin`.

### Call flow — the Phase-1 loop
```
POST /api/posts                 -> PostController.CreatePost -> PostService.CreatePost -> PostRepo.Insert -> MediaService.enqueue
GET  /api/discovery/talent      -> DiscoveryController.Search -> DiscoveryService.SearchTalent -> DiscoveryRepo.Query
POST /api/calls                 -> CastingController.PostCall (HIRER guard) -> CastingService.PostCall -> CallRepo.Insert
POST /api/calls/{id}/auditions  -> CastingController.SubmitAudition -> CastingService.SubmitAudition -> AuditionRepo.InsertIfAbsent
GET  /api/calls/{id}/auditions  -> CastingController.ListApplicants (owner HIRER) -> AuditionRepo.ListForCall
PATCH/api/auditions/{id}        -> CastingController.ReviewAudition (owner HIRER) -> CastingService.SetAuditionStatus
```

### `PostService.CreatePost(ctx, authorId, input) (Post, error)`
```
Core logic:
    Validate mediaType in {PHOTO,VIDEO}; caption length; craft tags are valid category ids
    processingStatus = PHOTO ? READY : PROCESSING ; publicationStatus = PUBLISHED (phase-1 instant) 
    post = PostRepo.Insert(...)                       // + PostCategory rows
    If VIDEO: MediaService.enqueueProcessing(post)    // provider callback flips READY/FAILED
    Return post
Edge cases (reject before touching state):
    Not signed in -> 401 ; suspended account -> 403
    Bad media ref / unknown category -> 422
    (publish gating by moderation is parked -> OQ-017)
```

### `DiscoveryService.SearchTalent(ctx, filters) ([]TalentCard, error)`
```
Core logic:
    Build a filtered query over users: craft (user_category), city, language (user_language),
        openToOpportunities, verified/pro, text match on name/username (ILIKE/trigram)
    Exclude users the caller has blocked or who blocked the caller
    Rank: open-to-opps first, then recent activity (phase-1 heuristic; AI/semantic is parked)
    Paginate (cursor, max 50); return TalentCards (id, name, crafts, city, badges, showreel/post ref)
Edge cases:
    Empty filters -> a sensible default (recent active talent) ; invalid category/language -> 422
    No results -> 200 empty ; always apply block filtering
```

### `CastingService.PostCall(ctx, hirerUserId, input) (CastingCall, error)`
```
Core logic:
    Load hirer; require hirer.canHire() (status VERIFIED)
    Validate title, category, deadline in the future
    call = CallRepo.Insert(status=OPEN)
    Return call
Edge cases (reject before touching state):
    Not a verified hirer -> 403 (the core trust gate) ; deadline in past -> 422 ; bad category -> 422
```

### `CastingService.SubmitAudition(ctx, talentUserId, callId, input) (Audition, error)`
```
Core logic:
    Load call; require status OPEN and deadline not passed
    audition = AuditionRepo.InsertIfAbsent(callId, talentUserId, mediaKey, note)   // UNIQUE dedupes
    If VIDEO self-tape: MediaService.enqueueProcessing(audition)
    Return audition                                 // visible ONLY to the call's hirer
Edge cases:
    Call closed / past deadline -> 409 ; applying twice -> returns existing (idempotent)
    Missing self-tape -> 422 ; minor without consent flag -> blocked (OQ-032)
```

### `CastingService.ListApplicants(ctx, hirerUserId, callId) ([]Audition, error)` / `SetAuditionStatus(...)`
```
Core logic (ListApplicants):
    Load call; require call.hirerUserId == hirerUserId (ownership) AND hirer VERIFIED
    Return AuditionRepo.ListForCall(callId)         // repo enforces hirer-only visibility
Core logic (SetAuditionStatus -> SHORTLISTED/DECLINED):
    Ownership + verified check; update status; (shortlist may reveal contact per consent)
Edge cases:
    Not the owning verified hirer -> 403 (private auditions never leak) ; unknown audition -> 404
```

### `HirerService.SubmitHirerApplication(...)` + `AdminService.VerifyHirer(...)`  (manual)
```
Core logic (submit): create/update Hirer(status=PENDING) with org details + evidence note.
Core logic (admin verify): admin sets status VERIFIED/REJECTED + reviewNote; stamp verifiedAt.
Edge cases: duplicate application -> update PENDING ; non-admin calling verify -> 403.
```

### `ProService.SubmitProApplication(...)` + `AdminService.ReviewPro(...)`  (manual, reuses `creators`)
```
Core logic (submit): upsert creators(status=SUBMITTED) + ProCredential rows (title/role/referenceUrl).
Core logic (admin review): set APPROVED/REJECTED/CHANGES_REQUESTED + note; on APPROVED set user pro badge.
Edge cases: credential missing a reference URL -> 422 ; non-admin -> 403.
```

### `SafetyService.ReportContent(...)` / `BlockUser(...)`
```
ReportContent: validate target exists + reason; insert Report(status=OPEN); idempotent per (reporter,target).
BlockUser: InsertIfAbsent Block(blocker,blocked); block filtering applied in feed/discovery/comments repos.
Edge cases: self-report/self-block -> 422 ; already blocked -> no-op 204.
```

**Module reuse:** `appctx` (current user + role), auth/OTP middleware, `common-pkg/storage` (via new
`media`), `categories` + seed, `config.*` enums, GORM repositories. New guards: `RequireVerifiedHirer`,
`RequireAdmin` (middleware), building on the existing session.

## 4. API structure

| Method | Path | Auth | Body | OK |
| --- | --- | --- | --- | --- |
| POST | /api/posts | User | `{mediaType, mediaKey, caption?, categoryIds[]}` | 201 |
| GET | /api/posts/{id} | Public* | — | 200 |
| DELETE | /api/posts/{id} | Owner | — | 204 |
| GET | /api/users/{username} | Public* | — | 200 (profile + posts) |
| PUT | /api/me/profile | User | `{city?, languages[]?, categoryIds[]?, openToOpportunities?, bio?}` | 200 |
| POST | /api/users/{id}/follow | User | — | 204 |
| DELETE | /api/users/{id}/follow | User | — | 204 |
| POST | /api/posts/{id}/likes | User | — | 204 |
| POST | /api/posts/{id}/comments | User | `{text}` | 201 |
| GET | /api/discovery/talent | User | query: craft,city,language,open,verified,q,cursor | 200 |
| POST | /api/pro/application | User | `{credentials:[{title,role,referenceUrl}]}` | 201 |
| POST | /api/hirer/application | User | `{orgName, orgType?, evidenceNote?}` | 201 |
| POST | /api/calls | Hirer | `{categoryId,title,requirements?,city?,language?,isPaid,deadline?}` | 201 |
| GET | /api/calls | User | filters | 200 |
| POST | /api/calls/{id}/auditions | User | `{mediaKey, note?}` | 201 |
| GET | /api/calls/{id}/auditions | Owner hirer | — | 200 |
| PATCH | /api/auditions/{id} | Owner hirer | `{status}` | 200 |
| GET | /api/me/auditions | User | — | 200 (my applications) |
| POST | /api/reports | User | `{targetType,targetId,reason}` | 201 |
| POST | /api/users/{id}/block | User | — | 204 |
| POST | /api/admin/hirers/{id}/verify | Admin | `{decision, note?}` | 200 |
| POST | /api/admin/pro/{userId}/review | Admin | `{decision, note?}` | 200 |

`Public*` = subject to OQ-022 (can logged-out users view).

## 5. Response examples (gin `{ "error": … }` envelope)
- **Create post 201** `{ "id":"…","mediaType":"VIDEO","processingStatus":"PROCESSING","publicationStatus":"PUBLISHED" }`
- **Search 200** `{ "results":[{"username":"asha","name":"Asha Kapoor","crafts":["Actor"],"city":"Mumbai","verifiedPro":true,"open":true}], "nextCursor":"…" }`
- **Submit audition 201** `{ "id":"…","castingCallId":"…","status":"SUBMITTED" }` · replay → `201` same row
- **Post call — not verified hirer 403** `{ "error":"only a verified hirer can post a casting call" }`
- **List applicants — not owner 403** `{ "error":"this audition list is private to the hiring team" }`
- **Validation 422** `{ "error":"deadline must be in the future" }`

## 6. Test cases & edge cases
**Unit** — CreatePost (photo READY / video PROCESSING / bad category) · SearchTalent (filters + block
exclusion + empty) · PostCall (verified-hirer gate + past deadline) · SubmitAudition (dedupe + closed
call) · ListApplicants (ownership gate) · ReportContent/BlockUser (self-target reject) · Pro/Hirer admin
review (non-admin 403).
**Integration** — one per API response above.
**Idempotency** — follow/like/audition/block twice → one row.
**Security/authz** — a non-owner hirer cannot read another call's auditions; a non-verified hirer cannot
post a call; a blocked user is excluded from discovery/feed/comments; audition media URL not issued to
non-owners.
**Edge** — minors consent gate; call at deadline boundary; media processing FAILED path; pagination max.

## 7. Cross-cutting decisions (confirm on approval)
- **Media provider (OQ-013):** recommend a managed provider (Mux / Cloudflare Stream) behind `internal/media`;
  self-tapes + posts share it. Needs your pick before build.
- **AuthZ:** roles on the session (`isHirerVerified`, `isPro`, `isAdmin`); guards `RequireVerifiedHirer`,
  `RequireAdmin`.
- **Manual verification:** admin endpoints only; no OAuth/AI/liveness this phase.
- **Trust & safety:** audition visibility + block filtering enforced in repositories; minors policy (OQ-032).
- **Publish gating (OQ-017):** instant publish in phase-1 unless you want a moderation hold.

## 8. What gets built on approval
`internal/{post,social,discovery,hirer,casting,safety,media,admin}` + `user` extensions; migrations;
routes in `cmd/api/main.go`; table-driven tests per §6; built to the `clean-code` skill. Product docs
updated (data-model, casting-and-hiring statuses).
