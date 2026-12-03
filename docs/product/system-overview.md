# System overview

**Status:** Current · **Last reviewed:** 2026-12-02

How the product is put together, at the level product and engineering both need. Section 1 is the
target shape; section 3 is what exists in code today, which still follows the old two-portal model.

## 1. Target shape

```
 ┌──────────────────────────────┐        ┌──────────────────────────┐
 │  Filmera app                 │        │  Admin panel (internal)  │
 │  viewers and creators        │        │  platform team           │
 └──────────────┬───────────────┘        └────────────┬─────────────┘
                │                                     │
                ▼                                     ▼
 ┌─────────────────────────────────────────────────────────────────┐
 │              Filmera API — Go modular monolith                   │
 │  auth · profiles · creators · videos · feed · interactions ·     │
 │  moderation · notifications                                      │
 └──────┬──────────────────┬──────────────────────────┬────────────┘
        ▼                  ▼                          ▼
   PostgreSQL        Redis (codes,           External video provider
                     sessions, cache)        (upload, storage, encoding,
                                              thumbnails, playback)
```

- **One user-facing app** and a **separate admin panel**
  ([ADR 0008](decisions/0008-one-app-and-admin-panel.md)). Web first; whether mobile apps ship at
  launch is open ([OQ-015](open-questions.md)).
- **One API, a modular monolith.** Modules are separated in code, not split into services.
  Services are extracted only when scale or operations justify it (blueprint §9.5).
- **Video never passes through the API.** The browser uploads straight to the video provider; the
  provider processes the video and reports back by webhook; playback is served by the provider
  ([Videos](features/videos.md)). Mux and Cloudflare Stream are the candidates
  ([OQ-013](open-questions.md)).
- **The admin panel is the only staff tool.** It replaces the token-protected on-call API.
- **Messaging is real time over WebSockets** (milestone 6,
  [ADR 0009](decisions/0009-delivery-milestones-and-professional-model.md)). Messages are saved
  first, then pushed; with more than one API instance, they are passed between instances through
  Redis.

## 2. Separation rules

| Rule | Why |
| --- | --- |
| One account per person; creator privileges are a property of the account, not a separate account. | A creator is also a viewer ([ADR 0008](decisions/0008-one-app-and-admin-panel.md)). |
| Creator-only actions (upload, publish, edit a creator profile) are checked by the API against the account's creator privileges. | The real security boundary is the API, not the app. |
| Admin endpoints are reachable only by platform team accounts and only from the admin panel. | Regular users must never reach moderation tools. |
| Video files are stored and served by the provider, never in PostgreSQL. | Cost and performance (blueprint §9.4). |

## 3. Current implementation status

The deprecated FilmXFund code was removed on 2026-12-02: the partner portal app, partner accounts,
organizations, KYC, document review and the on-call API. What remains is the investor login, which
is the base of the single Filmera app; renaming it is open ([OQ-014](open-questions.md)).

| Component | State | Fit with Filmera |
| --- | --- | --- |
| API: OTP login and signup | Live under `/api/investor/auth/*` | Carries over; the `investor` naming is to be replaced (OQ-014). |
| API: add a contact | Live under `/api/investor/contacts/otp/*` | Carries over (AUTH-015). |
| Web app | `frontend/investor_portal` (port 3000): phone login, signup (name), placeholder dashboard and landing, terms and privacy pages | Base of the Filmera app; to be renamed (OQ-014). |
| Shared frontend code | `frontend/shared`: design system, API client, login flow | Carries over. |
| Partner portal, organizations, KYC, document review, on-call API | Removed 2026-12-02 | Deprecated ([ADR 0007](decisions/0007-pivot-to-film-social-video-platform.md), [ADR 0008](decisions/0008-one-app-and-admin-panel.md)). |
| Profiles, creators, videos, social, feed, admin panel | Not started | V1 scope. |
