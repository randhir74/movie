# Filmera Stories + external share (Tier 1) — technical design

> Status: **Awaiting approval** · Author: Claude · Date: 2026-12-06 · Slug: `stories-and-external-share`
> Related specs: `docs/product/features/social-engagement.md` (SOC-006 share), `features/videos.md`, `data-model.md`
> New backend domains: `backend/internal/story/`, `backend/internal/share/`
> Note: requirement IDs below are proposed for the design; the `product-docs` skill owns the real IDs and a new `STORY` area prefix.

## 1. Use case

Filmera has permanent **Posts** (photo/video) but no lightweight, time-limited content and no way to
amplify reach to other networks. This adds two things:

1. **Stories** — a creator publishes a vertical photo/video that is visible for **24 hours**, shown in a
   stories tray and watched full-screen, then auto-expires.
2. **External share (Tier 1)** — when publishing or viewing a **Post or a Story**, the user can also
   share it to **Instagram / Facebook** (plus copy-link / system share sheet). This is a client-side
   deep-link/share-sheet flow — Filmera does **not** post on the user's behalf and no credentials leave
   the device (see the feasibility note; Tier 2 Graph-API auto-posting is explicitly out of scope).

**User stories**
- As a **creator**, I can publish a Story (vertical photo/video) that my followers see and that expires after 24h.
- As a **creator**, when I publish a Post or a Story, I can also share it to Instagram and/or Facebook.
- As a **viewer**, I can watch creators' active Stories full-screen, tap forward/back, and resume where I left off.
- As a **creator**, I can see how many people viewed my Story, who viewed it, and delete it before it expires.

**Functional requirements** (proposed)
1. STORY-001 — An approved creator can publish a Story from a vertical photo or video (video ≤ 60s).
2. STORY-002 — A Story is visible for 24h from publish, then auto-expires and disappears from all surfaces.
3. STORY-003 — A signed-in user sees a stories tray of the creators they follow, ordered unseen-first then newest.
4. STORY-004 — A viewer watches Stories full-screen; segments auto-advance and the viewer can go back/forward.
5. STORY-005 — A view is counted once per viewer per Story; the creator sees the count and viewer list. Own views are not counted.
6. STORY-006 — A creator can delete their own Story before expiry. A deleted or expired Story is gone (404).
7. STORY-007 — Video Stories follow the processing lifecycle (`UPLOADING→PROCESSING→READY|FAILED`); photos are `READY` at once.
8. STORY-008 — A Story can be reported (reuse the Report entity, add a `STORY` target).
9. SHARE-001 — From a published Post or active Story, a user can open a share sheet offering Instagram, Facebook, Copy link, and the system share sheet.
10. SHARE-002 — Facebook opens the FB share dialog for the content's canonical public URL (Open Graph preview).
11. SHARE-003 — Instagram: for Stories, open "Share to Instagram Stories" with the media asset where the runtime supports it; otherwise fall back to copy-link / system share sheet (IG has no web feed share).
12. SHARE-004 — Each external share is recorded (user, content, platform, time); recording is idempotent per (user, content, platform) within a short window.
13. SHARE-005 — Sharing is always optional and never blocks publishing; it has no side effect on the content itself.

**Non-functional**
- Expiry is **correct without depending on a job**: queries filter `expires_at > now()`; a periodic sweep only reclaims storage. Idempotent.
- View recording is high-frequency and must dedupe under concurrency (unique constraint).
- Share-target building is a **pure function** (no I/O), so it is fast and unit-testable; the backend only returns targets + records the share — the client performs the actual open.

**Scope**
- In scope: Stories create/view/feed/views/delete/expiry; external-share options (Tier 1) for Posts and Stories; share recording + analytics counts.
- Out of scope: Tier 2 Meta Graph-API auto-posting / OAuth account connect; story replies, reactions, DMs, highlights/archive, stickers/polls, scheduling.

## 2. Table structure / data model

Design decision: **Stories are a separate `story` table**, not a `kind` flag on `post`. Stories have a
different lifecycle (auto-expire, no drafts, per-viewer view tracking) and overloading `post` would make
its publication lifecycle ambiguous. Trade-off: a little duplication of media fields, bought back by a
clean, single-purpose lifecycle. `external_share` is **shared** by both content types.

### Structure blocks (`-` internal, `+` exported, `Type?` nullable)

```
class Story:
    - id: uuid
    - creatorId: uuid
    - mediaType: MediaType            // PHOTO | VIDEO
    - mediaUrl: string
    - thumbnailUrl: string?
    - durationSeconds: int?           // video only
    - processingStatus: ProcessingStatus   // UPLOADING | PROCESSING | READY | FAILED
    - status: StoryStatus             // PUBLISHED | DELETED
    - publishedAt: timestamptz
    - expiresAt: timestamptz          // = publishedAt + 24h
    - deletedAt: timestamptz?

    + isActive(now) -> bool           // status==PUBLISHED && deletedAt==null && expiresAt>now

class StoryView:
    - id: uuid
    - storyId: uuid
    - viewerUserId: uuid
    - viewedAt: timestamptz
    // UNIQUE(storyId, viewerUserId) -> one row per viewer (idempotent)

class ExternalShare:
    - id: uuid
    - userId: uuid
    - postId: uuid?                   // exactly one of postId / storyId set (CHECK)
    - storyId: uuid?
    - contentType: ContentType        // POST | STORY
    - platform: SharePlatform         // INSTAGRAM | FACEBOOK | COPY_LINK | SYSTEM | OTHER
    - sharedAt: timestamptz
```

### `story`  (model: `backend/internal/story/models/story.go`)

| Column | Type | Constraints | Notes |
| --- | --- | --- | --- |
| id | uuid | PK | |
| creator_id | uuid | FK → creator.id, not null | index |
| media_type | text | not null, in (`PHOTO`,`VIDEO`) | |
| media_url | text | not null | stored asset URL |
| thumbnail_url | text | null | |
| duration_seconds | int | null | video only |
| processing_status | text | not null, default `PROCESSING` | `UPLOADING/PROCESSING/READY/FAILED`; photo = `READY` |
| status | text | not null, default `PUBLISHED` | `PUBLISHED/DELETED` (expiry is derived from `expires_at`) |
| published_at | timestamptz | not null | |
| expires_at | timestamptz | not null | = published_at + 24h; index |
| deleted_at | timestamptz | null | soft delete |
| created_at / updated_at | timestamptz | not null, default now() | |

**Indexes:** `idx_story_creator_expires (creator_id, expires_at)` — serves the tray/profile active-story
query; `idx_story_expires (expires_at) WHERE status='PUBLISHED'` — serves the sweep.

### `story_view`  (model: `.../models/story_view.go`)

| Column | Type | Constraints | Notes |
| --- | --- | --- | --- |
| id | uuid | PK | |
| story_id | uuid | FK → story.id, not null | index |
| viewer_user_id | uuid | FK → user.id, not null | |
| viewed_at | timestamptz | not null, default now() | |

**Unique:** `uq_story_view (story_id, viewer_user_id)` — makes view recording idempotent (one row per viewer).

### `external_share`  (model: `backend/internal/share/models/external_share.go`)

| Column | Type | Constraints | Notes |
| --- | --- | --- | --- |
| id | uuid | PK | |
| user_id | uuid | FK → user.id, not null | index |
| post_id | uuid | FK → post.id, null | exactly one of post_id/story_id set |
| story_id | uuid | FK → story.id, null | |
| content_type | text | not null, in (`POST`,`STORY`) | redundant-but-explicit; matches the set FK |
| platform | text | not null, in (`INSTAGRAM`,`FACEBOOK`,`COPY_LINK`,`SYSTEM`,`OTHER`) | reuse `config.Platform*` names |
| shared_at | timestamptz | not null, default now() | |

**Constraint:** `CHECK ((post_id IS NOT NULL) <> (story_id IS NOT NULL))` — polymorphic-by-two-FKs keeps
real referential integrity (chosen over a single untyped `content_id`). **Index:** `(content_type, …)`,
`(user_id)`. Idempotency (SHARE-004) is enforced in the service by a recency check, not a DB unique (the
window is business logic, and nullable composite uniques are awkward).

**Reuse:** `creator_social_profile.platform` already uses `config.PlatformInstagram/PlatformFacebook/…`
— reuse those exact constants so platform names are consistent across the codebase. Reuse the `Report`
entity for STORY-008 by adding a `STORY` target type.

## 3. Functions and modules

Two new domains, laid out like `internal/user/`. **Share is its own module so both posts and stories
reuse one implementation** (clean-code reuse rule).

**Call flow — publish a story, then optionally share it:**

```
POST /api/stories                      -> StoryController.CreateStory()        // entry point for publishing
                                           -> StoryService.CreateStory()
                                              -> StoryRepository.Insert()
                                              -> (video) MediaService.enqueueProcessing()
GET  /api/stories/{id}/share-targets   -> ShareController.GetShareTargets()    // safe, no side effect
                                           -> ShareService.BuildShareTargets()  // PURE
POST /api/stories/{id}/shares          -> ShareController.RecordShare()
                                           -> ShareService.RecordShare()
                                              -> ShareRepository.InsertIfNotRecent()
```

### Module structure blocks

```
class StoryController:        // HTTP in/out only; file: story/controller/story_controller.go
    - stories: StoryService
    + CreateStory(c)                       // POST /api/stories   (ENTRY POINT)
    + GetTray(c)                           // GET  /api/stories/feed
    + GetStory(c)                          // GET  /api/stories/{id}
    + RecordView(c)                        // POST /api/stories/{id}/views
    + ListViewers(c)                       // GET  /api/stories/{id}/viewers  (owner)
    + DeleteStory(c)                       // DELETE /api/stories/{id}        (owner)

class StoryService:           // business rules; file: story/service/story_service.go
    - stories: StoryRepository
    - media: MediaService
    - clock: () -> time                    // injected, for testable expiry
    + CreateStory(ctx, creatorId, input) -> (Story, error)
    + RecordView(ctx, storyId, viewerId) -> error
    + ListViewers(ctx, storyId, ownerId) -> ([]Viewer, error)
    + DeleteStory(ctx, storyId, ownerId) -> error
    - processingStatusFor(mediaType) -> ProcessingStatus    // pure, unit-tested

class StoryRepository:        // data access only; file: story/repository/story_repository.go
    + Insert(ctx, story) -> (Story, error)
    + GetActiveByID(ctx, id) -> (Story?, error)             // PUBLISHED && deletedAt==null && expiresAt>now
    + ListActiveTrayForViewer(ctx, viewerId) -> ([]StoryGroup, error)   // join follows; unseen-first, newest
    + InsertView(ctx, storyId, viewerId) -> error           // ON CONFLICT DO NOTHING
    + CountViews(ctx, storyId) -> (int, error)
    + ListViewers(ctx, storyId) -> ([]Viewer, error)
    + SoftDelete(ctx, storyId) -> error
    + MarkExpiredBatch(ctx, now) -> (int, error)

class ShareService:           // reused by Post + Story; file: share/service/share_service.go
    - shares: ShareRepository
    - lookup: ShareableContentLookup        // interface implemented by post & story repos
    + BuildShareTargets(content) -> []ShareTarget           // PURE, no I/O
    + RecordShare(ctx, userId, ref, platform) -> (ShareResult, error)
```

### Per-function: Core logic + Edge cases (in call order)

```
Core logic (StoryController.CreateStory) — ENTRY POINT:
    Bind + validate JSON body into CreateStoryRequest
    creatorId = appctx.ApprovedCreatorID(c)        // via creator-guard middleware
    story = StoryService.CreateStory(ctx, creatorId, request.ToInput())
    Return 201 with ToStoryResponse(story)
```
```
Edge cases (reject before touching state):
    Not signed in -> 401
    Not an approved creator -> 403
    Malformed body -> 400 ; invalid field values -> 422
```

```
Core logic (StoryService.CreateStory):
    Validate mediaType in {PHOTO, VIDEO}; if VIDEO, durationSeconds <= 60
    publishedAt = clock.Now()
    expiresAt   = publishedAt + 24h
    processingStatus = processingStatusFor(mediaType)   // PHOTO -> READY, else PROCESSING
    story = StoryRepository.Insert(...)
    If VIDEO: MediaService.enqueueProcessing(story)
    Return story
```
```
Edge cases (reject before touching state):
    Missing media / bad mediaType -> ErrInvalidInput
    Video longer than 60s -> ErrInvalidInput
    (time comes from the injected clock, never time.Now())
```

```
Core logic (StoryService.RecordView):
    story = StoryRepository.GetActiveByID(storyId)
    If story is null -> ErrNotFound
    If viewerId == story.creatorId -> return nil        // don't count own view
    StoryRepository.InsertView(storyId, viewerId)        // ON CONFLICT DO NOTHING
    Return nil
```
```
Edge cases (reject before touching state):
    Expired or deleted story -> ErrNotFound
    Double-tap / concurrent first view -> UNIQUE(storyId,viewerId) dedupes, no error (idempotent)
```

```
Core logic (StoryExpiryService.ExpireDueStories) — periodic sweep:
    n = StoryRepository.MarkExpiredBatch(now)            // only expiresAt<=now AND status=PUBLISHED
    Enqueue media cleanup for the swept rows
    Return n
    // Correctness never depends on this: every read already filters by expiresAt.
```
```
Edge cases (reject before touching state):
    Runs twice / overlapping runs -> idempotent (filter excludes already-swept rows)
```

```
Core logic (ShareService.BuildShareTargets) — PURE:
    url = canonicalPublicUrl(content)                   // e.g. filmera.app/s/<id>
    FACEBOOK  -> facebookShareDialog(url)
    INSTAGRAM -> isStory ? igStoryAsset(content) : { fallback: SYSTEM }   // IG has no web feed share
    COPY_LINK -> url
    SYSTEM    -> url
    Return the list of ShareTargets
```
```
Edge cases (reject before touching state):
    Unknown platform -> caller returns 422
    (no I/O here -> unit-tested per platform)
```

```
Core logic (ShareService.RecordShare):
    Validate platform + content ref
    content = lookup.find(ref)                          // post or story, via ShareableContentLookup
    If not shareable (draft/removed post, deleted/expired story) -> ErrNotFound / forbidden
    ShareRepository.InsertIfNotRecent(userId, content, platform, window)   // idempotent record
    Return { target: BuildShareTargets(content)[platform] }
```
```
Edge cases (reject before touching state):
    Unknown platform -> 422
    Content not shareable -> 404 / 403
    Repeat (same user + content + platform) within window -> recorded once, still returns the target
```

`ShareController.GetShareTargets` / `RecordShare` are mounted on **both** `/api/posts/{id}/…` and
`/api/stories/{id}/…`, each passing its content type into the one `ShareService`. `GetShareTargets` is a
safe `GET` (no side effect) so entering/leaving the page or pressing back never mutates state.

**Module organization / reuse**
- `internal/story/{models,dto,repository,service,controller}` — the Stories domain.
- `internal/share/{models,dto,repository,service,controller}` — one share implementation used by posts and
  stories via the `ShareableContentLookup` interface. `BuildShareTargets` is pure and reusable.
- Reuse: `appctx` (current user), the creator-guard middleware, `config.Platform*` constants, `Report`.

## 4. API structure

| Method | Path | Auth | Request body | Success | Handler |
| --- | --- | --- | --- | --- | --- |
| POST | /api/stories | Creator | `{ mediaType: "PHOTO"\|"VIDEO", mediaUrl, durationSeconds? }` | 201 | `StoryController.CreateStory` |
| GET | /api/stories/feed | User | — | 200 | `StoryController.GetTray` |
| GET | /api/stories/{storyId} | User | — | 200 | `StoryController.GetStory` |
| POST | /api/stories/{storyId}/views | User | — | 204 | `StoryController.RecordView` |
| GET | /api/stories/{storyId}/viewers | Creator (owner) | — | 200 | `StoryController.ListViewers` |
| DELETE | /api/stories/{storyId} | Creator (owner) | — | 204 | `StoryController.DeleteStory` |
| GET | /api/{posts\|stories}/{id}/share-targets | User | — | 200 | `ShareController.GetShareTargets` |
| POST | /api/{posts\|stories}/{id}/shares | User | `{ platform: "INSTAGRAM"\|"FACEBOOK"\|"COPY_LINK"\|"SYSTEM" }` | 201 | `ShareController.RecordShare` |

## 5. Response examples (different payloads)

**Create story — success (201)**
```json
{ "id": "a3f1…", "mediaType": "VIDEO", "processingStatus": "PROCESSING",
  "publishedAt": "2026-12-06T10:00:00Z", "expiresAt": "2026-12-07T10:00:00Z" }
```

**Share-targets — success (200)**
```json
{ "contentType": "STORY", "shareUrl": "https://filmera.app/s/a3f1",
  "targets": [
    { "platform": "FACEBOOK", "url": "https://www.facebook.com/dialog/share?href=https%3A%2F%2Ffilmera.app%2Fs%2Fa3f1" },
    { "platform": "INSTAGRAM", "mode": "story-asset", "assetUrl": "https://cdn.filmera.app/a3f1.mp4", "fallback": "SYSTEM" },
    { "platform": "COPY_LINK", "url": "https://filmera.app/s/a3f1" },
    { "platform": "SYSTEM", "url": "https://filmera.app/s/a3f1" }
  ] }
```

**Record share — success (201)**
```json
{ "id": "b7c2…", "contentType": "STORY", "platform": "FACEBOOK", "sharedAt": "2026-12-06T10:05:00Z" }
```

**Validation error (422)** — matches the gin `{ "error": … }` envelope
```json
{ "error": "mediaType must be PHOTO or VIDEO" }
```

**Unauthorized (401) / Forbidden (403)**
```json
{ "error": "you must be an approved creator to publish a story" }
```

**Not found / gone (404)** — expired or deleted story
```json
{ "error": "this story is no longer available" }
```

**Idempotent replays**
- `POST /stories/{id}/views` sent twice → both return `204`; only one `story_view` row exists.
- `POST /stories/{id}/shares` for the same (user, content, platform) within the window → returns `201`
  with the existing record; the count does not increase.

## 6. Test cases and edge cases

**Unit**
- [ ] `StoryService_CreateStory_computesExpiry24hFromInjectedClock`
- [ ] `StoryService_CreateStory_photoIsReady_videoIsProcessing`
- [ ] `StoryService_CreateStory_rejectsBadMediaTypeAndTooLongVideo`
- [ ] `StoryService_RecordView_deduptesPerViewer_andSkipsOwnViews`
- [ ] `StoryService_RecordView_expiredOrDeleted_returnsNotFound`
- [ ] `StoryExpiryService_ExpireDueStories_isIdempotent`
- [ ] `ShareService_BuildShareTargets_perPlatform_facebookDialogUrl_igStoryAssetElseFallback`
- [ ] `ShareService_RecordShare_rejectsUnshareableContent_andUnknownPlatform`
- [ ] `ShareRepository_InsertIfNotRecent_dedupesWithinWindow`

**Integration / API** (one per response case above)
- [ ] create 201 · tray 200 · get 200/404 · view 204 · viewers 200/403 · delete 204 · share-targets 200 · share 201

**Idempotency**
- [ ] Record-view twice → one row. Record-share twice in window → one count.

**Edge cases**
- [ ] Empty tray (no followed creators active) → 200 with empty list, tray hidden in UI.
- [ ] Story expires exactly at boundary (`now == expires_at`) → treated as gone.
- [ ] Concurrent first-view by two requests → unique constraint, one row, no error surfaced.
- [ ] Share a draft/removed post or expired story → rejected.
- [ ] Pagination/limit on viewer list.

**Frontend (Stories tray, full-screen viewer, share sheet, composer)**
- [ ] Open the full-screen viewer, tap through, press **browser back** then forward → viewer closes/returns cleanly, timers/aborts are cleaned up, no double view-POST, no stuck overlay.
- [ ] Refresh / deep-link a story URL → restores that story if active, else a graceful "no longer available" (not a crash).
- [ ] Story segment index lives in the URL/route state so back/forward moves between segments predictably.
- [ ] Share sheet: double-tapping a platform does not fire two opens or two share-POSTs (guarded while in flight).
- [ ] Every async view has loading / empty / error states (reuse `shared/components/layout`).
- [ ] View-POST is fire-and-forget idempotent; a failed view never blocks watching.

## 7. What gets built on approval
- **Backend:** `internal/story/*`, `internal/share/*`, DB migrations (3 tables + indexes + check), routes in `cmd/api/main.go`, table-driven `_test.go` for every case above.
- **Frontend:** stories tray + full-screen viewer + story composer + share options sheet in the `shared` package, react-query hooks, zod schemas, reusing `shared/components/ui` and `layout`; vitest tests incl. navigation/idempotency.
- **Product docs** (via the `product-docs` skill): a new Stories feature spec with real `STORY-*` IDs, extend `SOC-006` for the IG/FB share options, a decision record for "Tier 1 share, no Graph-API", and a changelog entry.
- Implemented following the `clean-code` skill.
