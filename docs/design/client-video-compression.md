# Design — Client-side video compression (web)

| | |
| --- | --- |
| **Slug** | `client-video-compression` |
| **Status** | Approved — building in slices (Slice 1 first) |
| **Surface** | Filmera web app (`frontend/investor_portal`) |
| **Related** | [Videos spec](../product/features/videos.md) · memory: media-infra-decision · posts feature (`frontend/investor_portal/src/features/posts`) |
| **Author** | Product + eng |
| **Last reviewed** | 2026-12-17 |

> Design reflects the reviewed/approved requirements (merged after user feedback 2026-12-17).

---

## 1. Use case

**Problem.** A large video (e.g. 220 MB) is slow and fragile to upload. The browser can shrink the file
to ~720p *before* it leaves the device, so the upload is smaller and faster. The server already re-encodes
every upload to ≤720p (ffmpeg, CRF 24), so matching that target on the client makes the upload small AND
makes the server re-encode nearly a no-op — quality isn't lost twice.

**Who.** Any signed-in **Author** uploading a post from the web app.

**Why a Strategy pattern.** On the web, which compressor is available is decided at runtime by the browser
(`WebCodecs` on modern Chromium; maybe absent on Safari/Firefox). Same goal, interchangeable algorithms,
picked at runtime → Strategy pattern, **inside the one web client** (iOS/Android are separate apps that
compress natively).

### User stories
- As an Author on a modern browser, a large video is compressed to ~720p before upload → faster, fewer timeouts.
- As an Author on a browser without `WebCodecs`, my upload still works — it just sends the original (with a note if it's large).
- As an Author whose compression errors out, my post **still uploads** (the original). Never blocked.
- As an Author who picks a file over the hard limit, I'm told **before** any upload to use a smaller/shorter video.

### Functional requirements (each testable) — merged after review
- **FR0 (hard gate, validation)** — Before anything else, reject a file **over the server limit (1 GB,
  `MaxVideoBytes`)** with a clear message ("upload a shorter or smaller video"). Applies on **every**
  browser, compressed or not. This runs **before** compression, so no later path ever deals with an
  impossibly-large file.
- **FR1** — Below the hard gate, select a compression strategy from browser capability.
- **FR2** — **Always attempt compression** when a real strategy is supported and the file is **above a
  small 5 MB floor** (the floor only skips trivially-small clips, where re-encoding would cost quality for
  no real gain).
- **FR3** — If no real strategy is supported (e.g. Safari w/o WebCodecs), upload the original; if the file
  is large, show a **non-blocking note** (we **warn, not block** — resumable upload is the real fix).
- **FR4** — **Safe-to-fail:** any compression error → upload the original (file is already under the hard
  gate, so this is a reasonable attempt). Never blocks the post.
- **FR5** — **Never worse:** if the output ≥ input, keep the input.
- **FR6** — **Idempotency / double-submit:** while preparing+uploading, submit is disabled so a double
  click fires once. (True server-side dedupe via an `Idempotency-Key` is a **separate backend slice**,
  bundled with resumable upload — see §7.)
- **FR7** — The prepared file goes to the existing `POST /posts` — **no API change**.

### Non-functional requirements
- No backend change in this feature. No new API endpoint.
- Capability detection is cheap and synchronous; the heavy config check happens inside `compress` and
  falls back on failure.
- The hard-gate client limit mirrors the backend `MaxVideoBytes`; a comment ties them together.
- Navigation safety: no leaked object URLs; back/forward/refresh don't break the form; compression runs at
  submit time, off the render path.
- Target ~720p to match the server encode (avoid double quality loss).

### In scope
- Web client only.
- `VideoCompressionStrategy` interface + `PassthroughCompression` + pure `selectCompressionStrategy` +
  safe `prepareVideoForUpload` orchestrator + pure `validateVideoFile` (the hard gate).
- `WebCodecsCompression` (the real encoder) — **Slice 2**.
- Wiring into `upload-post.tsx` ("preparing" state + double-submit guard + too-large error) and two
  `content.ts` strings.
- Unit tests for the validator, selector, orchestrator and passthrough.

### Out of scope
- iOS/Android native compression (separate codebases).
- **Resumable/chunked (tus) upload** + **backend idempotency-key dedupe** — the agreed next slice.
- An `ffmpeg.wasm` strategy — future slot, not built.
- Server pipeline changes; a precise progress %.

### Assumptions (small, reversible)
- Current upload path is self-hosted (file → our API → disk → ffmpeg), not the provider model the stale
  `videos.md` still describes. Compression survives a later move to a provider.
- `WebCodecs` MP4 muxing needs one small dependency (`mp4-muxer`) — added in **Slice 2**.

---

## 2. Data model (TypeScript Structure blocks — no DB, no tables)

```
enum CompressionOutcome:
    compressed            // a strategy produced a smaller file
    skipped_small         // below the 5 MB floor; not worth compressing
    skipped_unsupported   // no real strategy in this browser
    kept_original_larger  // output was bigger; original kept
    failed_fallback       // strategy threw; original kept

type CompressTarget:
    + maxWidth: int = 1280
    + maxHeight: int = 720
    + videoBitrateBitsPerSecond: int = 2_000_000
    + mimeType: string = "video/mp4"

type CompressionResult:
    + file: File                 // the compressed file OR the original
    + outcome: CompressionOutcome
    + originalBytes: int
    + outputBytes: int

type VideoValidationError = "too_large"   // null = allowed

interface VideoCompressionStrategy:
    + name: string
    + isSupported() -> bool                                   // cheap, sync capability probe
    + compress(input: File, target: CompressTarget, signal?: AbortSignal) -> Promise<File>
```

```
class PassthroughCompression implements VideoCompressionStrategy:
    + name = "passthrough"
    + isSupported() -> true                 // always — the guaranteed fallback
    + compress(input, ...) -> input         // unchanged

class WebCodecsCompression implements VideoCompressionStrategy:   // Slice 2
    + name = "webcodecs"
    + isSupported() -> 'VideoEncoder' in window && 'VideoDecoder' in window
    + compress(input, target, signal) -> decode → scale → encode H.264 → mux MP4
```

```
module constants:
    + MAX_VIDEO_BYTES: int = 1 GB          // mirrors backend MaxVideoBytes — keep in sync
    + COMPRESS_FLOOR_BYTES: int = 5 MB
    + DEFAULT_TARGET: CompressTarget

module validate-video:
    + validateVideoFile(file, maxBytes?) -> VideoValidationError | null   // pure (FR0)

module select-strategy:
    + selectCompressionStrategy(strategies) -> VideoCompressionStrategy   // pure (FR1)

module prepare-video:
    + prepareVideoForUpload(input, deps?) -> Promise<CompressionResult>   // safe orchestrator
    - PrepareVideoDeps: { strategies?, target?, floorBytes?, signal? }    // injectable for tests
    - defaultStrategies: [PassthroughCompression]   // Slice 2 adds WebCodecsCompression first
```

### New files — `features/posts/compression/`
| File | What's in it | Tested? |
| --- | --- | --- |
| `types.ts` | Outcome, Target, Result, the Strategy interface | — |
| `constants.ts` | `MAX_VIDEO_BYTES`, `COMPRESS_FLOOR_BYTES`, `DEFAULT_TARGET` | — |
| `validate-video.ts` | `validateVideoFile` — the FR0 hard gate (pure) | ✓ unit |
| `passthrough-compression.ts` | the safe fallback | ✓ unit |
| `select-strategy.ts` | `selectCompressionStrategy` (pure) | ✓ unit |
| `prepare-video.ts` | `prepareVideoForUpload` (safe orchestrator) | ✓ unit |
| `webcodecs-compression.ts` | **Slice 2** — real encoder + `mp4-muxer` | manual / e2e |
| `index.ts` | public re-exports | — |

**Changed:** `upload-post.tsx` (gate + preparing state + double-submit guard), `content.ts` (two strings).
`api.ts`, `hooks.ts`, backend — **unchanged**.

---

## 3. Functions and modules (the walkthrough)

### Call flow
```
UploadPost.handleSubmit (upload-post.tsx, entry)
   -> validateVideoFile(video)                     (validate-video.ts)  // FR0 — blocks over 1 GB
   -> prepareVideoForUpload(video)                 (prepare-video.ts)   // best-effort, never rejects
        -> selectCompressionStrategy(strategies)   (select-strategy.ts)
        -> strategy.compress(file, target, signal) (webcodecs | passthrough)
   -> useCreatePost().mutate({ video: result.file, ... })   (unchanged) -> POST /api/posts
```

### 3.1 `UploadPost.handleSubmit` (entry — modified)
**Responsibility:** validate the file, prepare (compress) it, then hand the prepared file to the existing
create-post mutation; prevent double-submit.

```
Core logic (handleSubmit):
    Prevent default
    If no video chosen -> set noVideo error, return
    If already preparing or uploading -> return                 (FR6 double-submit guard)
    If validateVideoFile(video) == "too_large" -> set tooLarge error, return   (FR0)
    Clear error; set isPreparing = true
    try: result = await prepareVideoForUpload(video)            (never rejects)
    finally: set isPreparing = false
    createPost.mutate({ video: result.file, caption, crafts }, { onSuccess: go to /post/:id })
```
```
Edge cases:
    No video -> noVideo
    Over 1 GB -> tooLarge, no upload                            (FR0)
    Double click / re-submit while busy -> ignored             (FR6)
    prepareVideoForUpload never rejects -> no try/catch needed for it (finally only resets the flag)
    Navigate away mid-prepare -> onSuccess never fires; object URL cleanup already handles the preview
```

### 3.2 `validateVideoFile` (new — pure, FR0)
**Signature:** `validateVideoFile(file: File, maxBytes = MAX_VIDEO_BYTES) -> "too_large" | null`
**Responsibility:** the one hard gate — is this file within the server's limit?
```
Core logic: if file.size > maxBytes -> return "too_large"; else null
Edge cases: exactly maxBytes -> allowed (null); 0 bytes -> allowed here (server still rejects non-video)
```
Returns a **code**, not copy, so it's decoupled from `content.ts` and unit-testable.

### 3.3 `prepareVideoForUpload` (orchestrator — new, the safety core)
**Responsibility:** produce an upload-ready `File`, always — compression is best-effort; every skip, no-gain
or failure falls back to the original. **Never rejects.**
```
Core logic (prepareVideoForUpload):
    If input.size < floorBytes            -> keep(input, skipped_small)        (FR2 floor)
    strategy = selectCompressionStrategy(strategies)
    If strategy.name == "passthrough"     -> keep(input, skipped_unsupported)  (FR3)
    try:
        output = await strategy.compress(input, target, signal)
        If output.size >= input.size      -> keep(input, kept_original_larger) (FR5)
        return { output, compressed }
    catch:
        warn(...); keep(input, failed_fallback)                                (FR4)
```
```
Edge cases:
    below floor -> skipped_small · no real strategy -> skipped_unsupported
    throws (bad codec / aborted) -> failed_fallback · output not smaller -> kept_original_larger
```
**Pure/testable:** inject `deps.strategies` with fakes (smaller / throws / larger) — no browser needed.

### 3.4 `selectCompressionStrategy` (new — pure, FR1)
```
Core logic: return strategies.find(s => s.isSupported()) ?? new PassthroughCompression()
Edge cases: empty list / none supported -> passthrough (its isSupported() is always true)
```

### 3.5 `PassthroughCompression.compress` (new) — returns input; never throws. `isSupported()` = true.

### 3.6 `WebCodecsCompression.compress` (Slice 2 — I/O-heavy, the real encoder)
```
Core logic: probe config -> decode -> scale <=1280x720 (keep aspect) -> encode H.264 -> keep audio -> mux MP4 -> File
Edge cases (all throw -> orchestrator returns original): config unsupported · no video track · decode error · aborted
```
Not unit-tested for real encode (needs a browser+GPU); its guards are covered by selector/orchestrator
tests; the encode is verified manually + e2e.

### Module organization
All new code under `features/posts/compression/`. `prepareVideoForUpload`, `validateVideoFile` and the
types are **generic** (no posts-specific logic) — reusable by any future upload surface.

---

## 4. "API structure" — integration, not a new endpoint
No new endpoint; only the `File` handed to the existing call differs.

| Call | Method / path | Auth | Changes? |
| --- | --- | --- | --- |
| Create post | `POST /api/posts` (multipart `video`, `caption`, `crafts[]`) → 201 `Post` | session cookie | **None** — `video` is the prepared file |

The server still receives `video` and re-encodes it; a ~720p upload just makes that step near-instant.
(Server-side idempotency — a retried create returning the same post — is the separate backend slice.)

---

## 5. Outcome examples (the payloads are the validation + compression outcomes)

| Scenario | Input | Result |
| --- | --- | --- |
| **Over the hard limit** | 1.4 GB file | **Blocked before upload** — "upload a smaller/shorter video" (FR0) |
| Large video, modern browser | 220 MB .mov, Chrome | `compressed` → ~25–40 MB .mp4 uploaded |
| Small clip | 3 MB .mp4 | `skipped_small` → original 3 MB uploaded |
| Unsupported browser, large file | 220 MB, Safari | `skipped_unsupported` → original uploaded + **non-blocking note** |
| Odd / corrupt file | encode throws | `failed_fallback` → original uploaded |
| Already efficient | output ≥ input | `kept_original_larger` → original uploaded |

The `POST /posts` response is the **existing** shape in every non-blocked case (`201` with
`processing_status: "PROCESSING"`; `400`/`401` unchanged).

---

## 6. Test cases and edge cases

### Unit (vitest) — pure/orchestration core
- `validate-video.test.ts`: over limit → `too_large`; exactly at limit → `null`; under → `null`.
- `select-strategy.test.ts`: first supported picked; none supported → passthrough; empty list → passthrough.
- `prepare-video.test.ts` (inject fakes): below floor → `skipped_small` (no strategy called); smaller output
  → `compressed`; only passthrough → `skipped_unsupported`; throws → `failed_fallback` (does not reject);
  larger output → `kept_original_larger`; abort → `failed_fallback`.
- `passthrough-compression.test.ts`: returns exact input; `isSupported()` true.

### Behavioural (frontend) / nav / idempotency
- Over 1 GB → shows too-large error, `prepareVideoForUpload`/`mutate` **not** called.
- Submitting a valid video calls prepare once then `mutate` with `result.file`.
- Preparing → button disabled + "Preparing video…"; uploading → "Uploading…".
- **Double-click submits once** (FR6).
- Pick → back → return: no crash, no leaked object URL. Refresh on `/upload`: clean reset.

### Manual / e2e (Slice 2 — WebCodecs)
- Chrome: 200 MB → compressed .mp4 uploads + plays. Safari: original uploads + note shown; post works.

---

## 7. Scope, slices, and decisions (resolved)

**Slice 1 — framework (building now):** `types`, `constants`, `validateVideoFile`, `PassthroughCompression`,
`selectCompressionStrategy`, `prepareVideoForUpload`, the `upload-post.tsx` wiring (FR0 gate + preparing +
double-submit), content strings, and all unit tests. Behaviourally this adds the **real 1 GB gate** and the
double-submit guard; compression itself is a safe no-op (passthrough) until Slice 2.

**Slice 2 — the encoder:** `WebCodecsCompression` + `mp4-muxer` + the non-blocking "unsupported browser"
note, behind the same interface. Safe fallback means uploads keep working if it misbehaves.

**Separate slice — resumable upload + backend idempotency:** `Idempotency-Key` (UUID) per attempt →
backend unique-constraint dedupe → a retry returns the existing post (200) instead of a duplicate. This is
where true idempotency matters most (retries), so it ships with resumable upload, not here.

**Decisions (resolved with the user, 2026-12-17):**
1. Add `mp4-muxer` — **yes** (Slice 2).
2. **Thin slice** — Slice 1 then Slice 2.
3. Progress UI — **indeterminate** "Preparing…" now; real % later.
4. Floor — **5 MB** (quality protection for tiny clips).
5. Hard limit — **1 GB** block up front (mirrors `MaxVideoBytes`).
6. Unsupported + large-but-under-limit — **warn, not block**.

**Trade-off (unchanged):** this layer makes uploads **faster/more reliable**; it does **not** lower the
storage/egress bill (the server 720p re-encode governs that). That's why the safe fallback and the thin
slice matter, and why resumable upload is still the bigger reliability win.
