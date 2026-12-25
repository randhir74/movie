# Design — Resumable / chunked video upload

| | |
| --- | --- |
| **Slug** | `resumable-upload` |
| **Status** | **Approved — building, Slice A (backend) first** |
| **Surfaces** | Filmera backend (`internal/upload`, `internal/media`, `internal/post`) + web app |
| **Related** | [Videos spec](../product/features/videos.md) · [Client compression](client-video-compression.md) · memory: media-infra-decision · posts domain |
| **Author** | Product + eng |
| **Last reviewed** | 2026-12-25 |

> **Design-only.** No `backend/` or `frontend/` code changes until approved. Size: **large** (new domain),
> so full template + artifact + a thin-slice cut in §7.

---

## 1. Use case

**Problem.** A single `POST` of a whole video is one TCP stream: if it breaks at 80 %, everything is lost
and the user starts over. Large files on flaky mobile networks fail repeatedly. We need an upload that
**records progress durably and resumes from where it stopped**, with a progress bar.

**The core idea (the whole feature in one line):** the **server** tracks how many bytes it has durably
stored (the **offset**); to resume, the client asks the server for that offset and sends only the rest.
The server — not the client's memory — is the source of truth.

**Who.** Any signed-in **Author** posting a video from the web.

### User stories
- As an Author on a flaky connection, if my upload drops at 80 %, it **resumes from 80 %**, not from zero.
- As an Author, I see a **real progress bar** (bytes sent / total), not an indeterminate spinner.
- As an Author who refreshes the page mid-upload, the upload **continues** instead of restarting.
- As an Author, a retried/duplicated finalize **never creates two posts** for one upload.

### Functional requirements (each testable)
- **FR1 — Create:** client declares the total size up front; server creates an upload session (offset 0)
  and returns its id/URL. Reject a declared size over the resumable limit.
- **FR2 — Append:** client sends chunks in order, each tagged with its byte offset; the server appends and
  **persists the new offset**. A chunk whose offset ≠ the server's current offset is rejected (no gaps/overlaps).
- **FR3 — Resume:** a `HEAD` on the upload returns the current offset; the client continues from there
  (`file.slice(offset)`).
- **FR4 — Never exceed declared length:** cumulative bytes may never exceed the declared total.
- **FR5 — Finalize → post:** when complete, the client finalizes with caption + crafts; the server adopts
  the finished bytes into the media store, creates the post, and kicks off background processing.
- **FR6 — Idempotent finalize:** finalizing the same upload twice returns the **same post** (one upload →
  at most one post), enforced in the database, not in app memory.
- **FR7 — AuthZ:** only the session user who created an upload may HEAD/PATCH/finalize it.
- **FR8 — Expiry + reaper:** an abandoned upload expires and its partial bytes are deleted, so disk isn't
  leaked.

### Non-functional
- Durable across server restarts (metadata in Postgres; partial bytes on disk). Offset survives a crash.
- Finalize must **stream** disk→store (never read a multi-GB file fully into memory — unlike the current
  `StoreRaw`, which `io.ReadAll`s; fine for small single-POST, not for resumable).
- Per-upload append serialization (optimistic offset check); multi-instance prod needs a distributed lock
  (noted, not built in V1 dev).
- Abuse limits: cap concurrent in-progress uploads per user and total declared bytes, so a user can't open
  thousands of uploads to fill the disk.

### In scope (V1 — tus-to-our-server, offset model)
- New `internal/upload` domain: `UploadSession` model, repository, service, controller (tus core protocol).
- A `ChunkedUploadStore` interface + `LocalChunkedStore` (temp-file append) in `common-pkg/storage`.
- A streaming `media.AdoptUpload` that promotes a finished temp file into the media store.
- `PostService.CreatePostFromUpload` + `POST /api/posts/from-upload` + a `source_upload_id` column (idempotency).
- A background **reaper** for expired uploads.
- Frontend: `tus-js-client` (chunking, resume, progress) wired **after** the compression layer, replacing
  the direct multipart `POST` for video; a progress bar + resume-on-remount.

### Out of scope (deferred)
- **V2 — R2 multipart, direct-to-store (prod):** browser uploads parts straight to R2 via presigned URLs;
  our server only issues URLs + records parts + `CompleteMultipartUpload`. Different byte path (bytes never
  transit our server — the egress/cost win). The `UploadSession` domain is reused; the transport differs.
- Parallel chunk upload (tus is sequential; fine for V1).
- Photos / multi-media (separate feature).

### Decisions (resolved 2026-12-25 — see §7)
- **D1 — size limit = 500 MB, configurable.** This path's limit is read from config (`media.max_video_bytes`,
  per-environment in `config/<env>.yml`), **not** a hard-coded constant, defaulting to **500 MB**. The
  compression Slice 1 client gate is aligned to the same number. (The legacy 100 MB single-POST `MaxVideoBytes`
  is folded into this same config value so there is one limit.)
- **D2 — build the tus core ourselves.** We implement the tus core 1.0 verbs (3 endpoints) in our layered gin
  conventions + session auth, and reuse the mature `tus-js-client` on the web. `tusd` (embedded Go server,
  R2 `S3Store` for free) was the lower-code alternative but bends our routing/auth/testing conventions and
  uses a `.info` sidecar; we chose to own it. (See §3 note.)
- **D3 — Postgres for session metadata** (durable, queryable for the reaper) instead of tus's `.info`
  sidecar file. Partial bytes live on disk; the file's size is the physical truth for the offset.
- **D4 — `upload_id` *is* the idempotency key** for finalize (one upload → one post), enforced by a unique
  index on `posts.source_upload_id`. A separate `Idempotency-Key` header is therefore unnecessary.
- **D5 — reaper = 24-h upload TTL, 30-min ticker, both configurable** (`media.upload_ttl`,
  `media.reaper_interval`). Each appended chunk bumps `expires_at` so active/resumable uploads are never reaped
  mid-flight; only genuinely abandoned ones are collected.
- **D6 — frontend client = `tus-js-client`** (light, our own progress UI in the design system), not Uppy.

---

## 2. Table structure / data model

```
class UploadSession (internal/upload/models):
    + ID: uuid                 // PK
    + UserID: uuid             // FK users, index — owner (authz)
    + StorageKey: string       // temp key, e.g. uploads/{userID}/{id}
    + TotalBytes: int64        // declared Upload-Length
    + ReceivedBytes: int64     // cache of offset for metrics/listing; TRUTH = file size on disk
    + Status: string           // IN_PROGRESS | COMPLETED | ABORTED | EXPIRED
    + ContentType: string?     // from Upload-Metadata (optional)
    + Filename: string?        // optional, for display
    + PostID: uuid?            // set when finalized
    + CreatedAt / UpdatedAt: time
    + ExpiresAt: time          // index — reaper scans this

class Post (internal/post/models) — CHANGED:
    + SourceUploadID: uuid?    // UNIQUE — the finalize idempotency key (one upload -> one post)
```

**Column table — `upload_sessions` (new):**

| column | type | constraints | notes |
| --- | --- | --- | --- |
| id | uuid | PK, default gen_random_uuid() | the upload id (in the URL) |
| user_id | uuid | FK users, not null, index | owner; authz on every op |
| storage_key | text | not null | temp bytes location (`uploads/…`) |
| total_bytes | bigint | not null | declared size (FR1) |
| received_bytes | bigint | not null, default 0 | denormalized offset cache (truth = file size) |
| status | text | not null, default 'IN_PROGRESS' | lifecycle |
| content_type | text | nullable | optional metadata |
| filename | text | nullable | optional |
| post_id | uuid | nullable | set on finalize |
| created_at / updated_at | timestamptz | not null | |
| expires_at | timestamptz | not null, index | reaper: `status='IN_PROGRESS' AND expires_at < now()` |

**Column change — `posts`:**

| column | type | constraints | notes |
| --- | --- | --- | --- |
| source_upload_id | uuid | nullable, **unique** | idempotent finalize; nulls are distinct in PG so existing rows are fine |

**Indexes & why:** `upload_sessions.user_id` (authz + a user's uploads), `upload_sessions.expires_at`
(reaper scan), unique `posts.source_upload_id` (a duplicate finalize hits the unique violation → return the
existing post). **Migration:** AutoMigrate adds `upload_sessions` and the nullable `source_upload_id`; no
backfill (existing posts get NULL).

---

## 3. Functions and modules (the walkthrough)

> **Protocol note (A2):** V1 implements the **tus core 1.0** verbs ourselves: `POST` create, `HEAD` offset,
> `PATCH` append (`Content-Type: application/offset+octet-stream`, `Upload-Offset`, `Tus-Resumable: 1.0.0`).
> That's what `tus-js-client` speaks, so the browser side is a mature library, not hand-rolled.

### Call flow (four entry points + the reaper)
```
A. Create   POST  /api/uploads            -> UploadController.Create   -> UploadService.CreateUpload     -> repo.Insert + store.CreateUpload
B. Offset   HEAD  /api/uploads/:id        -> UploadController.Head     -> UploadService.GetOffset        -> repo.GetByID + store.UploadSize
C. Append   PATCH /api/uploads/:id        -> UploadController.Patch    -> UploadService.AppendChunk      -> store.UploadSize(verify) + store.AppendChunk + repo.UpdateReceived
D. Finalize POST  /api/posts/from-upload  -> PostController.FromUpload -> PostService.CreatePostFromUpload-> media.AdoptUpload + posts.Insert(source_upload_id) + store.AbortUpload + go Process
E. Reaper   (background ticker)           -> UploadService.ReapExpired -> repo.ListExpired + store.AbortUpload + repo.MarkExpired
```

### Structure block — the new modules
```
interface ChunkedUploadStore (common-pkg/storage):
    + CreateUpload(ctx, key) error                          // create empty temp object
    + AppendChunk(ctx, key, atOffset int64, chunk io.Reader) (newSize int64, err error)
    + UploadSize(ctx, key) (int64, error)                   // current bytes = the offset (stat)
    + OpenUpload(ctx, key) (io.ReadCloser, error)           // read finished bytes (streaming)
    + AbortUpload(ctx, key) error                           // delete temp bytes

class LocalChunkedStore implements ChunkedUploadStore:      // temp files under uploads/
    - rootDir: string
    // AppendChunk stats the file first and rejects atOffset != size (optimistic concurrency),
    // then O_APPEND-writes the chunk; newSize = size after write.

class UploadService:
    + CreateUpload(ctx, userID, totalBytes, meta) -> (UploadSession, error)
    + GetOffset(ctx, userID, id) -> (offset int64, total int64, err error)
    + AppendChunk(ctx, userID, id, atOffset, chunk io.Reader) -> (newOffset int64, err error)
    + ReapExpired(ctx) -> (reaped int, err error)
    - lockFor(id) sync.Mutex         // per-upload append serialization (V1 single instance)

class PostService (changed):
    + CreatePostFromUpload(ctx, userID, uploadID, caption, crafts) -> (*PostView, error)
```

### 3.1 `UploadService.CreateUpload` (entry A)
**Responsibility:** start a durable upload session and an empty temp object.
```
Core logic (CreateUpload):
    Reject if totalBytes <= 0 or > cfg.MaxVideoBytes (config, default 500MB)  (FR1)
    Reject if user already has >= MaxConcurrentUploads in IN_PROGRESS     (abuse limit)
    id = new uuid; key = "uploads/" + userID + "/" + id
    store.CreateUpload(key)
    repo.Insert(UploadSession{id, userID, key, totalBytes, received 0, IN_PROGRESS, expiresAt now+TTL})
    return session
Edge cases:
    totalBytes missing/0/over limit -> ErrInvalidInput / ErrVideoTooLarge
    too many concurrent uploads -> ErrTooManyUploads
    store create fails -> 500, no row inserted
```

### 3.2 `UploadService.GetOffset` (entry B — resume)
```
Core logic (GetOffset):
    s = repo.GetByID(id); reject if not found or s.UserID != userID        (FR7)
    offset = store.UploadSize(s.StorageKey)   // file size = truth
    return offset, s.TotalBytes
Edge cases:
    not found -> ErrUploadNotFound (404) · not owner -> ErrForbidden (403)
    already COMPLETED -> return offset == total (client stops) 
```

### 3.3 `UploadService.AppendChunk` (entry C — the heart)
**Responsibility:** append one chunk at the expected offset, durably, rejecting gaps/overlaps.
```
Core logic (AppendChunk):
    lock = lockFor(id); lock.Lock(); defer Unlock()        // serialize appends for this upload
    s = repo.GetByID(id); reject if not found / not owner / not IN_PROGRESS
    current = store.UploadSize(s.StorageKey)
    If atOffset != current -> ErrOffsetConflict (409)      (FR2, optimistic concurrency)
    If current + chunkLen > s.TotalBytes -> ErrInvalidInput (400)   (FR4)
    newSize = store.AppendChunk(s.StorageKey, atOffset, chunk)
    repo.UpdateReceived(id, newSize, status = newSize==TotalBytes ? COMPLETED : IN_PROGRESS)
    return newSize
Edge cases (reject before writing):
    not found 404 · not owner 403 · not IN_PROGRESS 409 · offset mismatch 409 ·
    would exceed total 400 · partial write / disk error -> 500, offset unchanged (truth = file size, so a
        failed append leaves the client's next HEAD correct)
```
> **Why the file size is the truth:** if the process crashes between the write and the DB `UpdateReceived`,
> the file is ahead of the DB cache. The next `HEAD` stats the file, so the client still resumes correctly;
> `received_bytes` is only a metrics cache.

### 3.4 `PostService.CreatePostFromUpload` (entry D — finalize, idempotent)
**Responsibility:** turn a finished upload into a published post, exactly once.
```
Core logic (CreatePostFromUpload):
    s = uploads.GetByID(uploadID); reject if not found / not owner / status != COMPLETED
    If s.PostID != nil -> return GetPost(s.PostID)         // idempotent fast path
    asset = media.AdoptUpload(ctx, userID, openFn = () => store.OpenUpload(s.StorageKey))  // streams, detects ext, validates magic bytes + size
    post = build Post{..., MediaKey: asset.Key, SourceUploadID: uploadID, PROCESSING, PUBLISHED}
    try posts.Insert(post, crafts):
        on unique-violation(source_upload_id) -> load & return the existing post   (FR6 race-safe)
    uploads.MarkFinalized(uploadID, post.ID); store.AbortUpload(s.StorageKey)      // temp bytes no longer needed
    go processInBackground(post.ID, asset)                 // reuse existing async Process
    return view(post)
Edge cases:
    upload not found 404 · not owner 403 · not COMPLETED 409 (ErrUploadIncomplete) ·
    adopted bytes not a valid video -> ErrUnsupportedVideo 415, mark upload ABORTED ·
    double finalize / race -> same post (PostID set, or unique violation caught)
```

### 3.5 `media.AdoptUpload` (new — streaming promote)
**Responsibility:** move a finished temp upload into the media store without loading it all into memory.
```
Core logic (AdoptUpload):
    r = openFn(); peek first 12 bytes -> detectVideoExtension (reuse); reject if unknown
    key = "videos/" + userID + "/" + uuid + ext
    files.Save(key, multiReader(peeked, rest))   // LocalStorage.Save streams via io.Copy
    return Asset{Key: key, PROCESSING}
Edge cases: unknown magic bytes -> ErrUnsupportedVideo · save fails -> error (finalize rolls back)
```
Contrast with `StoreRaw` (keeps `io.ReadAll` for the small single-POST path). Reusable `detectVideoExtension`
stays shared.

### 3.6 `UploadService.ReapExpired` (entry E — cleanup, FR8)
```
Core logic (ReapExpired):
    expired = repo.ListExpired(now)        // IN_PROGRESS AND expires_at < now, batched
    for each: store.AbortUpload(key); repo.MarkStatus(id, EXPIRED)
    return count
Run by a startup ticker (`media.reaper_interval`, default 30 min) in V1; a scheduled task later. A chunk append
bumps `expires_at = now + media.upload_ttl` (default 24 h) so active uploads are never reaped mid-flight.
```

### Module organization
- **New** `internal/upload/{models,repository,service,controller,dto}` — the session domain.
- **New** `common-pkg/storage`: `ChunkedUploadStore` interface + `LocalChunkedStore` (separate `uploads/` dir).
- **Changed** `internal/media`: add `AdoptUpload` (streaming); `detectVideoExtension` reused.
- **Changed** `internal/post`: `CreatePostFromUpload` in service, `FromUpload` controller, `source_upload_id`
  in model/repo; the existing `CreatePost` (direct multipart) stays for small/legacy uploads.
- **Changed** config: `media.max_video_bytes` (default 500 MB), `media.upload_ttl` (default 24h),
  `media.reaper_interval` (default 30m) in `config/<env>.yml` + the config struct; constants
  `UploadKeyPrefix="uploads/"`, `TusResumableVersion="1.0.0"`, `MaxConcurrentUploadsPerUser`, upload statuses
  in `config/constants.go`.
- **Changed** `cmd/api/main.go`: wire `LocalChunkedStore`, `UploadService`, routes, start the reaper ticker.
- **Pure/unit-testable:** offset-conflict logic, exceed-length check, idempotent-finalize branch, reaper
  selection — all testable with a fake `ChunkedUploadStore` + fake repo. Disk I/O is isolated in `LocalChunkedStore`.

---

## 4. API structure (tus core + finalize)

| Method / path | Auth | Request | Success | Handler |
| --- | --- | --- | --- | --- |
| `POST /api/uploads` | session | headers `Upload-Length`, optional `Upload-Metadata`; `Tus-Resumable: 1.0.0` | `201` + `Location`, `Upload-Offset: 0` | `UploadController.Create` |
| `HEAD /api/uploads/:id` | session (owner) | `Tus-Resumable` | `200` + `Upload-Offset`, `Upload-Length`, `Cache-Control: no-store` | `UploadController.Head` |
| `PATCH /api/uploads/:id` | session (owner) | `Content-Type: application/offset+octet-stream`, `Upload-Offset: N`, body = chunk | `204` + `Upload-Offset` (new) | `UploadController.Patch` |
| `POST /api/posts/from-upload` | session (owner) | JSON `{ upload_id, caption?, crafts?[] }` | `201` Post (or `200` on replay) | `PostController.FromUpload` |

AuthZ: all require a session; HEAD/PATCH/finalize additionally require the upload's `user_id == session user`.
Validation: `Upload-Length` > 0 and ≤ `cfg.MaxVideoBytes` (config, default 500 MB); `Upload-Offset` must equal the server offset;
cumulative ≤ total. Error envelope matches gin `{ "error": "…" }` and the existing `writePostError` status map.

---

## 5. Response examples

**Create — 201**
```
HTTP/1.1 201 Created
Location: /api/uploads/9b1f…         Upload-Offset: 0   Tus-Resumable: 1.0.0
{ "id": "9b1f…", "upload_url": "/api/uploads/9b1f…", "offset": 0, "total_bytes": 734003200 }
```
**Resume (HEAD) — 200**
```
HTTP/1.1 200 OK
Upload-Offset: 356515840   Upload-Length: 734003200   Cache-Control: no-store
```
**Append chunk — 204** → `Upload-Offset: 361758720`
**Offset conflict — 409** (client re-HEADs and continues)
```json
{ "error": "upload offset does not match; re-check the current offset" }
```
**Over the size limit at create — 413**
```json
{ "error": "video is too large" }
```
**Finalize — 201** → the existing `Post` shape (`processing_status: "PROCESSING"`, `publication_status: "PUBLISHED"`).
**Finalize replay (same upload again) — 200** → the **same** Post (no duplicate).
**Finalize before complete — 409**
```json
{ "error": "upload is not complete" }
```
**Not owner — 403** `{ "error": "not your upload" }` · **Unknown upload — 404** `{ "error": "upload not found" }`

---

## 6. Test cases and edge cases

### Backend unit (fake `ChunkedUploadStore` + fake repo)
- CreateUpload: over limit → too-large; 0 → invalid; too many concurrent → error; happy → IN_PROGRESS, offset 0.
- AppendChunk: offset == current → appends, offset advances; **offset mismatch → 409, nothing written**;
  would exceed total → 400; reaching total → status COMPLETED.
- GetOffset: not owner → 403; not found → 404; returns file size as offset.
- CreatePostFromUpload: not COMPLETED → 409; happy → post with `source_upload_id`; **second call → same post**
  (PostID set *and* unique-violation path); adopted bytes invalid → 415 + upload ABORTED.
- ReapExpired: selects only IN_PROGRESS past expiry; aborts store + marks EXPIRED.
- `LocalChunkedStore` (real temp dir): append sequential chunks → file grows; `UploadSize` == bytes written;
  append at wrong offset rejected; `OpenUpload` streams the full bytes; `AbortUpload` removes the file.

### Integration / API (one per §5 case)
201 create · 200 HEAD offset · 204 append · 409 offset conflict · 413 over-limit · 201 finalize ·
200 finalize replay · 409 finalize-incomplete · 403 not-owner · 404 unknown.

### Idempotency & concurrency
- Finalize twice (sequential and concurrent) → exactly one post.
- Two PATCHes at the same offset race → one wins, the other gets 409 (per-upload lock + offset check).

### Frontend (vitest + manual)
- Resume: kill the connection mid-upload → `tus-js-client` HEADs and continues from the offset.
- Refresh mid-upload → fingerprint in `localStorage` lets it resume (not restart).
- Progress bar reflects bytes sent; finalize → navigate to `/post/:id`.
- Back/forward, double-submit guard, error/retry states render. Compression runs **before** the tus upload.

---

## 7. Scope, slices, and decisions

**V1 — tus-to-our-server (this design):**
- **Slice A (backend):** `internal/upload` domain + `LocalChunkedStore` + `media.AdoptUpload` +
  `CreatePostFromUpload` + `source_upload_id` + reaper + the 3 tus endpoints + finalize. Fully unit/integration
  tested. This is the heart and is independently verifiable with `curl`/tests.
- **Slice B (frontend):** `tus-js-client` wired after the compression layer in `upload-post.tsx` — progress
  bar, resume-on-remount, error/retry; finalize → watch page.

**V2 — R2 multipart, direct-to-store (deferred, prod):** browser → R2 via presigned part URLs; server issues
URLs, records parts, `CompleteMultipartUpload`. Reuses the `UploadSession` domain; **bytes never transit our
server** (the egress/cost win). Different `ChunkedUploadStore`-style impl + a presign endpoint.

**Decisions — all resolved 2026-12-25:**
1. **Size limit:** **500 MB, configurable** via `media.max_video_bytes` in `config/<env>.yml` (one limit for
   both the resumable path and the single-POST path); the compression Slice 1 client gate is aligned to it.
2. **Build tus core ourselves** (3 endpoints, our conventions, reuse `tus-js-client`) — not `tusd`.
3. **Slice A (backend) first, then Slice B (frontend)**, one by one.
4. **Reaper:** 30-min ticker, 24-h upload TTL, both configurable (`media.reaper_interval`, `media.upload_ttl`).
5. **Keep both** the direct multipart `POST /api/posts` and the resumable path; resumable becomes primary.
6. **Client lib: `tus-js-client`** (light, our own progress UI), not Uppy.

**Trade-off, stated plainly.** V1 routes bytes through our server (fine for dev and modest prod), so it does
**not** by itself save egress — V2 (direct-to-R2) is what keeps bytes off our compute. V1's win is
**reliability + resume + progress**; V2's added win is **cost**. Building V1 first is right because the
`UploadSession` domain, finalize, idempotency and reaper are all reused by V2 unchanged.
