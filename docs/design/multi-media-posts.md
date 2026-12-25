# Design — Multi-media posts (photos + videos, with audio)

| | |
| --- | --- |
| **Slug** | `multi-media-posts` |
| **Status** | Proposed — awaiting approval (design only, no code) |
| **Surfaces** | Filmera backend (`internal/post`, `internal/upload`, `internal/media`) + web app |
| **Related** | [Videos spec](../product/features/videos.md) · [Resumable upload](resumable-upload.md) · [Client compression](client-video-compression.md) · memory: media-infra-decision |
| **Author** | Product + eng |
| **Last reviewed** | 2026-12-25 |

> **Design-only.** No `backend/` or `frontend/` changes until approved. Size: **large** (a post goes
> from single-media to an ordered gallery), so full template + artifact + a thin-slice cut in §7.
> Brings the milestone-3 "photos as well as videos (with audio)" scope (videos spec §1) forward.

---

## 0. The audio question (answered first, because it shapes the design)

**Does audio get dropped today? No.** Two facts from the current code:
- The server encode keeps audio: `ffmpeg … -c:v libx264 … -c:a aac -b:a 128k … +faststart`
  (`internal/media/processor.go`). When ffmpeg isn't installed, the **raw file is stored unchanged**,
  so its audio is preserved either way.
- The player and the upload preview use `<video controls>` with **no `muted` attribute**, so sound
  plays once the user hits play.

So a normally-uploaded post already has sound. If a clip seemed silent it was almost certainly a
source file with no audio track (the tiny test clips used in smoke tests have none), or a browser
autoplay-muted state.

**Where audio *can* be lost — and the rule this design sets:** the one place is **client-side
compression** (the WebCodecs encoder, compression Slice 2, not yet built). `VideoEncoder` encodes
**video frames only**; a naive muxer that writes just the video track produces a **silent** file.

- **FR-AUDIO:** any client compression MUST also decode and re-encode the **audio** track (Web Audio /
  `AudioEncoder` → AAC) and mux both tracks, **or** fall back to uploading the original file. The
  pipeline must **never upload a silent re-encode**. A test asserts the compressed output still has an
  audio track (and we fall back when it can't).
- **Feed autoplay (future):** autoplay muted with a visible **tap-to-unmute** toggle that remembers
  the choice; the watch page plays with sound. (Feed isn't built yet — noted, not in this slice.)

---

## 1. Use case

**Problem.** A post holds exactly one video today. Creators showcase work that is naturally a **set**:
a photo series from a shoot, a reel plus stills, several takes. They need **one post with several
items — photos and videos mixed — in an order they choose**, shown as a swipeable gallery.

**Who.** Any signed-in Author creating a post from the web; any viewer watching it.

### User stories
- As an Author, I can add **several photos and videos to one post** and **order** them.
- As an Author, I can see **per-item upload progress**, remove an item, and pick which is the **cover**.
- As an Author, my videos keep their **audio**.
- As an Author, I can add **alt text** to a photo so it's accessible and discoverable.
- As a viewer, I **swipe through** the gallery; videos play with sound; a still-processing video shows a
  placeholder while the rest of the gallery works.

### Functional requirements (each testable)
- **FR1 — Multi-item post:** a post has 1..N ordered media items (`MAX_ITEMS`, default **10**), each a
  photo or a video.
- **FR2 — Mixed types:** photos and videos can be combined in one post, in any order.
- **FR3 — Per-item upload:** every item is uploaded through the resumable upload layer (videos chunked;
  photos in one chunk) and then adopted into the post.
- **FR4 — Order & cover:** the Author sets the order; **position 0 is the cover** shown in feeds/grids.
  Reordering changes the cover.
- **FR5 — Per-item processing & status:** each video item processes independently; the gallery shows a
  per-item placeholder until that item is `READY`. The post is viewable as soon as it exists.
- **FR6 — Limits & validation:** ≤ `MAX_ITEMS` items; each **video ≤ 500 MB** (the configured limit),
  each **photo ≤ 5 MB**; at least **1** item required to publish.
- **FR7 — Idempotent finalize:** finalizing the same set of uploads twice yields **one** post (enforced
  in the DB on each item's `source_upload_id`, plus a per-post idempotency key).
- **FR8 — Audio preserved:** see §0 / FR-AUDIO.
- **FR9 — Alt text:** a photo item may carry `alt_text` (≤ `MAX_ALT_LENGTH`), rendered as the image's
  `alt`.
- **FR10 — AuthZ:** only the owner of every referenced upload may finalize them into a post; only the
  author may edit/delete the post.

### Non-functional
- Viewer sees the post immediately; items fill in as they process (no all-or-nothing wait).
- Reuses the resumable upload + media facade unchanged in shape (one more `MediaType`), per the
  modular-interfaces preference.
- HEIC/HEIF (iPhone) photos: browsers often can't decode them — reject with a clear message in this
  slice (convert later). Flagged in §7.

### In scope (this design, thin slice in §7)
- `post_media` child table + backfill of existing single-media posts.
- Generalised upload sessions that carry `media_type` (VIDEO|PHOTO); photo adopt path in `media`.
- `POST /api/posts/from-uploads` (ordered list) → one post with N items; idempotent.
- Carousel viewer (swipe, dots, per-item processing, audio) + multi-upload UI (reorder, cover,
  per-item progress, remove, alt text).

### Out of scope (deferred)
- Server-side **image variants** (web-size + thumbnail like the 720p video tier) — store photos as-is
  for now; add later for bandwidth.
- **Edit media after publish** (add/remove/reorder on an existing post); per-item delete.
- Feed autoplay/mute UX (feed not built); drag-to-reorder polish (use up/down + drag if cheap).
- Client **WebCodecs** compression itself (compression Slice 2) — but FR-AUDIO binds it when built.

### Assumptions & decisions to confirm (flagged)
- **A1 — one post model, not "video post" vs "photo post":** a post is a gallery of mixed items. ✔ recommend.
- **A2 — cover = position 0** (reorder to change), no separate cover column. ✔ recommend (simplest).
- **A3 — photos go through the same upload sessions** (one chunk) rather than a separate photo endpoint,
  so finalize is uniform. ✔ recommend (reuse; modular).
- **A4 — `post_media` is the single source of truth;** existing `posts.media_*` columns are backfilled
  into it and then ignored (dropped in a later migration). Needs sign-off (migration + backfill).
- **A5 — per-post idempotency key** (client-generated UUID sent on finalize) in addition to per-item
  `source_upload_id`, so a double-click can't create two posts even before any item records its post.

---

## 2. Table structure / data model

```
class PostMedia (internal/post/models) — NEW:
    + ID: uuid                 // PK
    + PostID: uuid             // FK posts, index
    + Position: int            // 0-based order in the gallery; 0 = cover
    + MediaType: string        // PHOTO | VIDEO
    + MediaKey: string         // storage key of the stored file
    + ThumbnailKey: string?    // video: generated; photo: none for now
    + DurationSeconds: int?     // video only
    + Width: int?               // for aspect-ratio framing
    + Height: int?
    + AltText: string?          // photo accessibility / caption
    + ProcessingStatus: string  // UPLOADING | PROCESSING | READY | FAILED (per item)
    + SourceUploadID: uuid?     // UNIQUE — the upload this item was adopted from (idempotency)
    + CreatedAt / UpdatedAt

class Post (internal/post/models) — CHANGED:
    + MediaCount: int           // number of items (denormalised, for grids)
    + ProcessingStatus: string  // ROLLUP: PROCESSING if any item is; FAILED if any failed; else READY
    // media_key / thumbnail_key / duration_seconds / media_type: DEPRECATED, backfilled into PostMedia
    + CoverMediaID: uuid?        // = the position-0 item; cached for cheap feed/grid reads
    + SourceIdempotencyKey: uuid? // UNIQUE — per-post finalize idempotency (A5)

class UploadSession (internal/upload/models) — CHANGED:
    + MediaType: string         // VIDEO | PHOTO — decides the size limit + adopt path
```

**Column table — `post_media` (new):**

| column | type | constraints | notes |
| --- | --- | --- | --- |
| id | uuid | PK | |
| post_id | uuid | FK posts, not null, index | gallery owner |
| position | int | not null | 0-based; unique per post with `(post_id, position)` |
| media_type | text | not null | PHOTO \| VIDEO |
| media_key | text | not null | stored file |
| thumbnail_key | text | nullable | |
| duration_seconds | int | nullable | video |
| width / height | int | nullable | framing |
| alt_text | text | nullable | ≤ MAX_ALT_LENGTH |
| processing_status | text | not null | per item |
| source_upload_id | uuid | nullable, **unique** | idempotent adopt |
| created_at / updated_at | timestamptz | not null | |

**Indexes & why:** `post_media(post_id, position)` unique (order + fast gallery read), `post_media.source_upload_id`
unique (idempotent adopt), `posts.source_idempotency_key` unique (idempotent create), `posts.cover_media_id`
(feed/grid cover). **Migration & backfill:** add `post_media`, new `posts` columns, `upload_sessions.media_type`
(default VIDEO for existing rows); **backfill** one `post_media` row per existing post from its `media_*`
columns (position 0, status copied), set `media_count=1`, `cover_media_id`, `processing_status` rollup.

---

## 3. Functions and modules (walkthrough)

### Call flow (finalize is the new entry; per-item upload reuses the resumable layer)
```
Per item (already built): POST /api/uploads (media_type) -> PATCH… -> COMPLETED           (upload domain)
Create post:   POST /api/posts/from-uploads
   -> PostController.CreateFromUploads
   -> PostService.CreatePostFromUploads(userID, items[], caption, crafts, idempotencyKey)
       for each item, in order:
           uploads.GetByID + owner/complete checks
           media.AdoptUpload (detects PHOTO or VIDEO by magic bytes; streams into store)
       posts.InsertGallery(post, mediaItems, crafts)   // one tx; ON CONFLICT on idempotency key -> return existing
       for each VIDEO item: go processItemInBackground(item)   // reuse media.Process
Watch:  GET /api/posts/:id -> PostView{ items:[...] ordered } -> Carousel
```

### Structure block — changed/added modules
```
class PostService (changed):
    + CreatePostFromUploads(ctx, userID, items []FinalizeItem, caption, crafts, idemKey) -> (*PostView, error)
    - adoptItem(ctx, userID, FinalizeItem) -> (PostMedia, error)         // reuse media.AdoptUpload
    - processItemInBackground(postID, mediaID, Asset)                    // per-item, reuse media.Process

struct FinalizeItem:
    + UploadID: string
    + AltText: string?

class PostRepository (changed):
    + InsertGallery(ctx, post *Post, items []PostMedia, craftSlugs []string) -> (final *Post, created bool, err)
    + MediaFor(ctx, postID) -> []PostMedia                               // ordered by position
    + UpdateItemProcessing(ctx, mediaID, mediaKey, thumbKey?, duration?, status) error

class Media (changed):
    + AdoptUpload(ctx, userID, mediaType, open) -> (Asset, error)        // PHOTO: detect image, store, READY;
                                                                          // VIDEO: as today (PROCESSING)
    - detectImageExtension(header) (ext, ok)                            // jpg/png/webp magic bytes; reject HEIC
```

### 3.1 `PostService.CreatePostFromUploads` (entry)
```
Core logic:
    reject if len(items) == 0 or > MAX_ITEMS                                   (FR1/FR6)
    if idemKey present and a post already has it -> return that post            (FR7, A5 fast path)
    built = []
    for index, item in items:
        session = uploads.GetByID(item.UploadID); reject if !found/!owner/!COMPLETED   (FR10)
        asset = media.AdoptUpload(userID, session.MediaType, open(session.key))         (FR3, FR8 via compression rule)
        built.append(PostMedia{ position:index, type:session.MediaType, key:asset.Key,
                                altText:item.AltText, status:asset.ProcessingStatus,
                                sourceUploadID:session.ID })
    post = Post{ author, caption, crafts, PUBLISHED, mediaCount:len, cover=built[0], idemKey }
    (finalPost, created) = posts.InsertGallery(post, built, crafts)    // ON CONFLICT(idem/ source_upload) -> existing
    if !created: delete the assets just adopted; return view(finalPost)
    for each VIDEO item: uploads.MarkFinalized; store.AbortUpload; go processItemInBackground(...)
    return view(finalPost)
Edge cases (reject before writing):
    0 items 400 · > MAX_ITEMS 400 · any upload not found 404 / not owner 403 / not complete 409 ·
    a PHOTO upload whose bytes aren't jpg/png/webp (e.g. HEIC) -> 415 with a convert-and-retry message ·
    duplicate finalize (idem key or any source_upload_id already used) -> same post (FR7)
```

### 3.2 `media.AdoptUpload` (changed — now type-aware)
```
Core logic:
    peek first bytes
    if mediaType == VIDEO: detectVideoExtension (as today) -> store -> PROCESSING
    if mediaType == PHOTO: detectImageExtension (jpg/png/webp) -> store -> READY (no transcode yet)
    unknown/again HEIC -> ErrUnsupportedPhoto / ErrUnsupportedVideo
Edge cases: shorter-than-magic file -> unsupported; HEIC/HEIF -> unsupported (clear message)
```

### 3.3 Carousel (frontend) — `components/post-gallery.tsx`
```
Core logic:
    items = post.media ordered by position
    render a horizontal snap-scroll track; one slide per item
    VIDEO ready -> <video controls playsInline> (audio on); processing -> per-item placeholder; failed -> notice
    PHOTO -> <img alt={item.alt_text}>
    dots / "n of N" counter; prev/next buttons; left/right arrow keys; swipe (native scroll-snap)
    deep-link: ?i=<index> selects the starting slide (restores on refresh/back)
Edge cases: single item -> no dots/arrows; mixed aspect -> fixed max-height frame, letterbox (object-contain)
```

### Module organization
- **New** `internal/post/models/post_media.go`; `post` repo/service/dto/controller gain the gallery paths.
- **Changed** `internal/media`: `AdoptUpload(mediaType, …)` + `detectImageExtension`.
- **Changed** `internal/upload`: `UploadSession.MediaType` + the create endpoint accepts it; photo size limit.
- **Changed** `config`: `MAX_POST_MEDIA_ITEMS=10`, `MAX_ALT_LENGTH`, image magic bytes; photo limit stays 5 MB.
- **Frontend** `features/posts/`: `post-gallery.tsx` (viewer), a rewritten `upload-post.tsx` (multi-item strip),
  a `useMediaUploads` hook orchestrating N resumable uploads with per-item progress, `api.createFromUploads`.
- **Reusable/testable:** the per-item adopt, the rollup-status computation, idempotent `InsertGallery`,
  ordering, and the carousel index/deep-link logic — all unit-testable with fakes.

---

## 4. API structure

| Method / path | Auth | Request | Success | Handler |
| --- | --- | --- | --- | --- |
| `POST /api/uploads` | session | `Upload-Length`, **`Upload-Metadata` incl. `mediatype`** (video/photo) | `201` | `UploadController.Create` |
| `POST /api/posts/from-uploads` | owner of each upload | JSON `{ items:[{upload_id, alt_text?}], caption?, crafts?[], idempotency_key }` | `201` Post+items (or `200` replay) | `PostController.CreateFromUploads` |
| `GET /api/posts/:id` | session | — | `200` Post with ordered `media[]` | `PostController.GetPost` |

The existing single `POST /api/posts/from-upload` can stay as a thin wrapper (one-item list) during
transition, or be removed once the UI uses the multi endpoint. AuthZ + validation mirror the resumable
design; errors use the gin `{ "error": … }` envelope.

---

## 5. Response examples

**Create (201)** — one post, ordered items:
```json
{
  "id": "p1", "caption": "Shoot day", "media_count": 3,
  "processing_status": "PROCESSING",
  "media": [
    { "position": 0, "media_type": "PHOTO", "media_url": "…/a.jpg", "alt_text": "wide shot", "processing_status": "READY" },
    { "position": 1, "media_type": "VIDEO", "media_url": "…/b.mp4", "duration_seconds": 42, "processing_status": "PROCESSING" },
    { "position": 2, "media_type": "PHOTO", "media_url": "…/c.jpg", "processing_status": "READY" }
  ],
  "crafts": [], "author": { "username": "…" }
}
```
**Replay (200)** — same `idempotency_key` → the **same** post (no duplicate).
**Validation (400)** `{ "error": "a post can have at most 10 items" }` · empty list `{ "error": "add at least one photo or video" }`
**Unsupported photo (415)** `{ "error": "this image type isn't supported — upload JPEG, PNG or WebP" }` (covers HEIC)
**Not owner (403)** · **Upload not complete (409)** · **Unknown upload (404)** — as resumable design.

---

## 6. Test cases and edge cases

### Backend unit (fakes)
- CreatePostFromUploads: 0 items → 400; > MAX_ITEMS → 400; happy mixed order → post with items in order,
  cover = item 0, rollup PROCESSING when a video is processing; **replay with same idempotency_key → same post**;
  any upload not owned → 403; not complete → 409; a photo upload that isn't jpg/png/webp → 415.
- `media.AdoptUpload`: VIDEO path unchanged (PROCESSING); PHOTO jpg/png/webp → READY; HEIC → unsupported.
- rollup status: all READY → READY; one PROCESSING → PROCESSING; one FAILED → FAILED.
- `InsertGallery`: positions persisted; duplicate `source_upload_id` or idempotency key → existing post.

### Integration / API (one per §5 case)
201 mixed create · 200 replay · 400 empty · 400 over-limit · 415 HEIC · 403 not-owner · 409 not-complete · GET with ordered media.

### Frontend (vitest + manual)
- Multi-select adds items; reorder changes order and cover; remove an item; per-item progress; **audio present** after upload.
- Carousel: swipe/arrows/dots; `?i=` deep-link restores the slide on refresh/back; single item hides controls;
  a processing video shows a placeholder while siblings play; mixed aspect ratios letterbox cleanly.
- Double-submit guarded; leaving mid-upload aborts; HEIC shows the convert-and-retry message.

---

## 7. Scope, slices, and decisions

**Thin slice (recommended to build first):**
- `post_media` + backfill + `UploadSession.MediaType` + `media.AdoptUpload(photo)` +
  `POST /posts/from-uploads` (idempotent) + the **carousel viewer** + the **multi-item uploader**
  (reorder, cover=position 0, remove, per-item progress, alt text) + **FR-AUDIO** honored by whatever
  compression exists (today: passthrough keeps audio).

**Deferred:** server image variants/thumbnails, HEIC conversion (reject for now), edit-media-after-publish,
feed autoplay/mute UX, drag-reorder polish beyond basic.

**Suggested additions (your call — recommendations in bold):**
1. **Cover = position 0, reorder to change** — no extra UI. *(in)*
2. **Alt text per photo** — accessibility + search; cheap. *(in)*
3. **Reorder + remove per item**, "Add more" — core to a gallery. *(in)*
4. **Mixed-aspect framing** (fixed-height, letterboxed) — avoids jumpy carousels. *(in)*
5. HEIC/HEIF: **reject with a clear message now**, convert later. *(in, minimal)*
6. Server **image variants + thumbnails** (web-size, like the 720p video tier) — bandwidth. *(later)*
7. **Mute/unmute with remembered preference**; feed autoplay muted. *(later — feed not built)*
8. **Edit a post's media after publish** (add/remove/reorder). *(later)*
9. Per-item analytics (which slide gets watched). *(later)*
10. Drag-to-reorder (vs up/down). *(nice-to-have in the slice if cheap)*

**Decisions to confirm:** A1 one post model ✔ · A2 cover=position 0 ✔ · A3 photos via upload sessions ✔ ·
A4 `post_media` single source of truth + backfill (sign off the migration) · A5 per-post idempotency key ·
MAX_ITEMS = 10? · include alt text in the slice? · reject HEIC (vs convert) for now?
