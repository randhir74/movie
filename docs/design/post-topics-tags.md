# Feature design — Post topics (open, free-text tags)

- **Slug:** `post-topics-tags`
- **Status:** Implemented (2026-12-25) — approved as-is (D1 dictionary, D2 ASCII, D3 10/30, D4 drop silently); BE+FE live-verified
- **Size:** Medium (new table + one request field + one UI control). Full template; artifact included.
- **Author:** Claude (with user)
- **Date:** 2026-12-25

---

## 0. One-line summary

Add an **open, free-text "Topics" field** to the post composer, stored as normalized tags, **separate
from the controlled "craft" chips** — so everyone (not just pros with a craft) can describe a post for
social discovery, and so the ranking plan can later weight new/rare tags lower.

### Why topics are separate from crafts (the load-bearing decision)

| | **Crafts** (exists: `post_categories`) | **Topics** (this feature) |
|---|---|---|
| Vocabulary | Controlled list of `categories` (Director, Editor…) | Open — anything the user types |
| Job | Professional discovery / hiring filters | Social discovery — what the content is about |
| Must be controlled? | **Yes** — free text fragments search (`Editor`/`editor`/`film editor`) | No — open is the point |
| Who uses it | Mostly creators / pros | **Everyone**, incl. viewers with no craft |

Making the craft box free-text was rejected: it breaks the hiring-side filtering that crafts exist for.
Topics are a parallel, additive concept. Both are optional.

---

## 1. Use case

**User stories**
- As a **creator**, I can add topics like `noir`, `short-film`, `color-grade` to my post so people
  browsing those topics find my work — on top of tagging my craft.
- As a **normal viewer** who has no "craft", I can still tag a post (`behind-the-scenes`, `on-set`) so it
  isn't left untagged.
- As **anyone**, I can remove a topic I added before posting, and I'm stopped from adding junk
  (empty, symbol-only, absurdly long, or more than the cap).
- As the **feed/ranking** (future), I can tell an established topic from a brand-new one, so a freshly
  invented hashtag can't be spammed for reach.

**Functional requirements** (each testable)
1. The composer has a Topics input: type text, confirm with Enter / comma → it becomes a removable chip.
2. Topics are **normalized** on entry (both client and server): strip a leading `#`, trim, lowercase,
   collapse internal whitespace to `-`, keep only letters/digits/`-`, collapse repeated `-`, trim `-`.
3. A topic that normalizes to empty, or exceeds `MaxTagLength`, is **dropped silently** (not an error).
4. Duplicate topics (after normalization) are **de-duplicated**; order of first appearance is kept.
5. At most `MaxPostTags` topics per post; extras beyond the cap are dropped silently.
6. Topics are **optional**; a post with zero topics is valid. Crafts remain optional and unchanged.
7. Both create paths accept topics: `POST /api/posts/from-uploads` (JSON) and `POST /api/posts`
   (multipart). The post response includes `tags: string[]` (normalized names, in order).
8. Finalizing the **same** uploads twice (idempotent replay) creates **one** post and counts each tag's
   usage **once** — no double increment.

**Non-functional**
- AuthZ: only the signed-in author may set tags on their own post (same as crafts today).
- Validation produces the gin `{ "error": "…" }` envelope only for structural errors; bad individual
  tags are dropped, not 400.
- Server normalization is authoritative; the client mirror is UX only.
- Scale: tag writes happen inside the existing post-create transaction; one extra indexed read/write
  per tag.

**In scope**
- Data model, normalization util, write path on both create endpoints, response field, composer UI,
  display on the watch page, tests.

**Out of scope (noted, not built now)**
- Browsing/filtering posts by tag (`GET /api/posts?tag=`), tag autocomplete/suggestions, trending tags.
- The ranking algorithm itself (this only *stores the signal* — usage count + age — it needs).
- Editing tags after publish.

---

## 2. Table structure / data model

```
class Tag:                           // internal/post/models/tag.go  (table: tags)
    + ID: uint            PK, auto
    + Name: string        not-null, uniqueIndex   // canonical normalized form, e.g. "short-film"
    + UsageCount: int     not-null, default 0     // posts that use it; drives ranking weight
    + CreatedAt: time     // first time anyone used it → "age" signal for ranking
    + UpdatedAt: time

class PostTag:                       // internal/post/models/tag.go  (table: post_tags)
    + PostID: uuid        PK part 1, FK -> posts.id
    + TagID:  uint        PK part 2, FK -> tags.id, index   // index serves "posts by tag" later
    + CreatedAt: time
```

- **Relationship:** Post N:M Tag through `post_tags`. Composite PK `(post_id, tag_id)` makes a post↔tag
  pair unique, so re-attaching is a no-op (idempotency).
- **Index `post_tags(tag_id)`** — serves the future "all posts with tag X" query; the composite PK
  already serves "tags of post X".
- **`tags.name` uniqueIndex** — one row per distinct topic; the dictionary we increment.
- **Migration:** `AutoMigrate(&Tag{}, &PostTag{})` in `cmd/api/main.go`. No backfill — existing posts
  simply have no topics (valid per FR-6).
- **No soft-delete** on tags; rows are durable (ranking reads history).

> Alternative considered (Decision D1): a single `post_tags(post_id, tag text)` with no dictionary.
> Simpler, but the age/frequency signal for ranking (FR of the "lower weight for new tags" plan) then
> needs a `GROUP BY` scan instead of an authoritative counter. Recommending the dictionary.

---

## 3. Functions and modules

### Call flow (gallery path; the multipart path is the same minus media)

```
POST /api/posts/from-uploads
  -> PostController.CreatePostFromUploads        (read tags from JSON body)
     -> PostService.CreatePostFromUploads(..., tags)
        -> tags.Normalize(tags)                  (pure: clean + dedupe + cap)   [reusable module]
        -> PostRepository.InsertGallery(post, items, craftSlugs, normalizedTags)
           -> attachTags(tx, postID, normalizedTags)   (upsert dict, insert join, bump usage)  [in tx]
        (on read) PostService.view -> PostRepository.TagsFor(postID) -> response.tags
```

### 3.1 `tags.Normalize` — the reusable, pure core

```
module tags:  internal/common-pkg/tags/normalize.go      // generic, unit-tested, no I/O
```

```
func Normalize(raw []string) []string
```
- **Responsibility:** turn a caller's raw topic strings into the final, storable, ordered, de-duplicated,
  capped list. One job; pure; the single source of truth the client mirrors.
- **Logic:**
  1. For each raw string, call `normalizeOne(raw)`.
  2. Skip ones that come back empty.
  3. Skip ones already seen (set membership), keeping first-appearance order.
  4. Stop once `config.MaxPostTags` have been collected.
  5. Return the slice.

```
func normalizeOne(raw string) string      // unexported helper, also pure
```
- **Logic:** trim spaces → strip a single leading `#` → lowercase → replace each run of disallowed chars
  (anything not `a-z`, `0-9`) with a single `-` → trim leading/trailing `-` → if length > `MaxTagLength`
  return `""`.
- **Edge cases (return "" to drop):** empty / whitespace-only; symbol-only (`"!!!"` → `""`); `"#"` alone;
  over-length after cleaning. `"  #Short Film!! "` → `"short-film"`; `"Color___Grade"` → `"color-grade"`.

> Decision D2: ASCII `[a-z0-9-]` only for v1 (clean ranking keys, simplest). Unicode topics
> (non-English) are a flagged follow-up — see decisions.

### 3.2 `PostRepository.attachTags` — the I/O side, idempotent

```
func attachTags(tx *gorm.DB, postID uuid.UUID, names []string) error   // unexported, runs in the create tx
```
- **Responsibility:** ensure each name exists in `tags`, link it to the post, and bump `usage_count`
  exactly once per new link.
- **Logic:**
  1. If `names` empty → return nil.
  2. For each name: `INSERT INTO tags(name,usage_count) VALUES(name,0) ON CONFLICT(name) DO NOTHING`,
     then load its id (or `RETURNING`).
  3. `INSERT INTO post_tags(post_id,tag_id) … ON CONFLICT DO NOTHING`; capture **rows affected**.
  4. If the join row was newly inserted, `UPDATE tags SET usage_count = usage_count + 1 WHERE id = ?`.
  5. Return nil.
- **Edge cases:** re-finalize of the same uploads never reaches here, because `InsertGallery` short-
  circuits on the `source_idempotency_key` conflict and returns the existing post (so usage is counted
  once — FR-8). Even if it did run, step 3's `DO NOTHING` + the rows-affected guard keeps `usage_count`
  correct. Concurrent first-use of a new tag by two posts: the `ON CONFLICT DO NOTHING` + per-row bump is
  safe under the unique index.

### 3.3 `PostRepository.TagsFor` — read for the view

```
func (r *PostRepository) TagsFor(ctx, postID string) ([]string, error)
```
- **Responsibility:** return a post's topic names, in attach order (`post_tags.created_at`, then name).
- **Edge cases:** none / post not found → empty slice, not an error.

### 3.4 Wiring (small changes, existing functions)

```
PostService.CreatePostFromUploads(ctx, userID, items, caption, crafts, tags, idempotencyKey)   // +tags
PostService.CreatePost(ctx, userID, input)  // CreatePostInput gains Tags []string
PostService.PostView                         // gains Tags []string
PostService.view(...)                        // calls TagsFor, fills view.Tags
PostRepository.InsertGallery(post, items, craftSlugs, tagNames)   // +tagNames, calls attachTags
PostRepository.Insert(post, craftSlugs, tagNames)                 // +tagNames
postStore interface (service)                // signatures updated to match
dto.ToPostResponse                           // adds Tags: view.Tags
```

### Module organization
- **Pure, reusable:** `internal/common-pkg/tags` (`Normalize`, `normalizeOne`) — no DB, unit-tested,
  usable later for profile tags / search. (Honors the modular-interfaces preference.)
- **I/O:** `attachTags` / `TagsFor` in `internal/post/repository/post_repository.go`.
- **Models:** `internal/post/models/tag.go`.
- **Config:** `MaxPostTags = 10`, `MaxTagLength = 30` in `config/constants.go`.

---

## 4. API structure

### `POST /api/posts/from-uploads`  (auth: session; author = caller)
Request body gains optional `tags`:
```
{ "items": [ { "upload_id": "…", "alt_text": "…" } ],
  "caption": "…", "crafts": ["editor"], "tags": ["#Noir", "short film"],
  "idempotency_key": "…" }
```
- `tags`: optional `string[]`. Server normalizes, dedupes, caps at `MaxPostTags`. Handler:
  `PostController.CreatePostFromUploads`.

### `POST /api/posts`  (auth: session; multipart)
- Adds repeated `tags` form values (like `crafts`). Handler: `PostController.CreatePost`.

### Response (both, and `GET /api/posts/{id}`)
`PostResponse` gains `"tags": ["noir","short-film"]` (normalized names, in order).

---

## 5. Response examples

**201 Created (success, with topics)**
```json
{
  "id": "8b781ee1-…",
  "caption": "Night exterior test",
  "crafts": [ { "slug": "editor", "name": "Editor" } ],
  "tags": ["noir", "short-film", "color-grade"],
  "media_count": 2,
  "media": [ { "position": 0, "media_type": "VIDEO", "processing_status": "PROCESSING" } ],
  "processing_status": "PROCESSING"
}
```

**201 Created (topics normalized & dropped)** — request `tags: ["#Noir", "noir", "!!!", "  ", "Short Film"]`
```json
{ "tags": ["noir", "short-film"] }
```
*(`#Noir`→`noir`; duplicate `noir` dropped; `!!!` and blank drop; `Short Film`→`short-film`.)*

**201 Created (no topics)** — request omits `tags` or sends `[]`
```json
{ "tags": [] }
```

**400 Bad Request (structural error only)** — e.g. missing `items`
```json
{ "error": "a post needs at least one media item" }
```
*(Bad individual tags never cause 400 — they're dropped.)*

**401 Unauthorized** — no session
```json
{ "error": "authentication required" }
```

**Idempotent replay (same `idempotency_key`)** → returns the **existing** post unchanged; each tag's
`usage_count` stays as it was after the first create (counted once).

---

## 6. Test cases and edge cases

**Unit — `tags.Normalize` / `normalizeOne` (`internal/common-pkg/tags/normalize_test.go`)**
- `#Noir` → `noir`; `  Short Film!! ` → `short-film`; `Color___Grade` → `color-grade`.
- empty / whitespace / `#` / symbol-only → dropped.
- over `MaxTagLength` → dropped.
- dedupe keeps first order: `["a","A","a"]` → `["a"]`.
- cap: 12 valid inputs → first `MaxPostTags`.

**Unit — repository (`post_repository_test.go`, if DB-backed) / service fakes**
- `attachTags` inserts new tag with `usage_count = 1`; a second **different** post reusing it → 2.
- re-finalize same uploads → one post, `usage_count` unchanged (FR-8).
- `TagsFor` returns attach order; unknown post → empty.

**Service (`post_service_test.go`)**
- create-from-uploads with raw tags → `view.Tags` normalized + capped.
- create with no tags → `view.Tags == []`.
- tags don't affect craft resolution (unknown craft still errors as today).

**API / integration**
- response includes `tags`; the "normalized & dropped" example reproduces exactly.
- replay doesn't double-count.

**Frontend**
- `normalizeTag` util tests mirror the Go cases (same in/out).
- `TagsInput`: Enter adds; comma adds; duplicate ignored; remove chip; cap blocks the 11th; `#` stripped;
  pasting `"a, b, c"` adds three.
- Composer: back/refresh doesn't crash (tags are local form state, cleared on fresh mount — consistent
  with caption); submit still double-guarded; no change to idempotency key behavior.

---

## 7. What I'll build on approval (following `clean-code`)

**Backend**
- `internal/common-pkg/tags/normalize.go` (+ test) — pure `Normalize`.
- `internal/post/models/tag.go` — `Tag`, `PostTag`.
- `config/constants.go` — `MaxPostTags`, `MaxTagLength`.
- `post_repository.go` — `attachTags`, `TagsFor`; `InsertGallery`/`Insert` gain `tagNames`.
- `post_service.go` — thread `tags` through create paths; `PostView.Tags`; `view()` fills it; `postStore`
  interface updated.
- `post_controller.go` — read `tags` (JSON array + multipart repeated field).
- `post_dto.go` — `tags` in `PostResponse`.
- `cmd/api/main.go` — `AutoMigrate(&Tag{}, &PostTag{})`.

**Frontend**
- `shared/components/ui/tags-input.tsx` — generic chip-input primitive (value/onChange/max/normalize).
- `features/posts/upload/normalize-tag.ts` (+ test) — mirrors the Go rules.
- `features/posts/constants.ts` — `MAX_POST_TAGS`, `MAX_TAG_LENGTH`.
- `features/posts/content.ts` — Topics label/hint/placeholder.
- `upload-post.tsx` — a Topics section under the craft chips (local `tags` state).
- `features/posts/api.ts` + `types.ts` — `tags` in request + `Post`.
- `watch-post.tsx` — show topics under crafts.

**Decisions to confirm**
- **D1:** tags **dictionary + join** (recommended, ranking-ready) vs. a single `post_tags(post_id, tag)`
  (simpler, no counter). — *Recommend dictionary.*
- **D2:** v1 tags are **ASCII `[a-z0-9-]`**; Unicode/non-English topics deferred. — *OK for MVP?*
- **D3:** caps `MaxPostTags = 10`, `MaxTagLength = 30`. — *Good defaults?*
- **D4:** invalid individual tags are **dropped silently** (not 400). — *Agree?*

On approval I'll implement BE + FE with tests for every case above, run `go test ./...` and
`pnpm check && pnpm build`, and verify live.
