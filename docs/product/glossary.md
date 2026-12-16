# Glossary

**Status:** Current · **Last reviewed:** 2026-12-02

Use these terms consistently in the UI, API, code and documentation. If two words could mean the
same thing, the one listed here wins.

| Term | Definition | In code / data |
| --- | --- | --- |
| **User** | Anyone with a Filmera account. Every user is a viewer; some are also creators. One person has one account ([ADR 0008](decisions/0008-one-app-and-admin-panel.md)). | Not built yet |
| **Viewer** | A user acting as an audience member: watching, following, liking, commenting, saving, sharing. | — |
| **Creator** | A user whose **creator application** has been approved, giving them **creator privileges**: they can publish videos and have a creator profile. | — |
| **Profile setup** | The page a new user completes on first login: name, username, and for creators categories, photo and bio. For creators it is also their creator application. | — |
| **Creator application** | A user's request for creator privileges: category, bio, links and work samples, reviewed by the platform team. Statuses in the [data model](data-model.md). | — |
| **Creator category** | The creator's craft, for example acting, dancing, comedy, storytelling, director, casting director. The full launch list is open (OQ-012). | — |
| **Professional** | A creator in a hiring category, such as director, casting director or producer. Not a separate account type ([ADR 0009](decisions/0009-delivery-milestones-and-professional-model.md)). | — |
| **Hirer** | A **separate verified account type** (casting director, producer, director, production house) that posts casting calls, views auditions and hires talent. Distinct from Author/Creator/Verified Pro; verified before any hiring action ([Casting and hiring](features/casting-and-hiring.md)). **Proposed.** | Not built yet |
| **Casting call** | A role a verified hirer posts; talent apply with a video audition. **Proposed.** | — |
| **Video audition** | A self-tape talent submit to a casting call, visible only to that call's hirer unless the talent opts into a discoverable pool. **Proposed.** | — |
| **Post** | A piece of content a creator publishes: a photo or a video. | — |
| **Open to opportunities** | A creator's setting showing they want to be contacted for work. | — |
| **Talent search** | Searching creators by category, city and language to hire them. | — |
| **Opportunity inquiry** | A professional's request to work with a creator, which the creator accepts or declines. | — |
| **Message request** | A first message from someone the receiver doesn't follow; it waits until accepted. | — |
| **Creator approval** | The platform has accepted a creator application. It is **not** identity verification. | — |
| **Identity verification** | A check that a person is who they say they are. Separate from creator approval; not designed yet (OQ-016). | — |
| **Video** | A piece of content published by a creator. Has a duration band, a content type and a visibility, which are independent. | — |
| **Duration band** | How long a video is: Shorts (20–30 s), Medium (5–15 min), Long (20–30 min), Extended (45+ min). Not a content type. | — |
| **Content type** | What a video is: acting reel, short film, behind-the-scenes, interview, audition, review, tutorial, making-of, vlog, film project. | — |
| **Visibility** | Who can see a video. V1 values in [Videos](features/videos.md). Separate from the paid access levels of later phases. | — |
| **Publish / Unpublish** | Make a processed video visible according to its visibility / hide it again without deleting it. | — |
| **Feed** | The list of videos on the home screen: recent, popular and followed creators' videos. | — |
| **Report** | A user flagging a video (or comment) as inappropriate, for the platform team to review. | — |
| **Platform team** | Filmera staff who use the admin panel to review applications and reports and enforce policies. | — |
| **Admin panel** | The internal app the platform team uses. Not available to regular users. | — |
| **OTP** | One-time password: a 6-digit code sent to the user's phone or email to log in or to verify a contact. | `otp:*` keys in Redis |
| **Contact** | A user's mobile number or email. Stored only once verified with an OTP. | `phone_number`, `email` |
| **Account status** | Whether a user may log in (`active`, `suspended`, `deleted`). Set only by the system or the platform team. | `status` |
| **Session** | A logged-in state, held in an HttpOnly cookie. | `inv_session_id` (name to change with OQ-014) |
| **Subscriber-only content** | *Later (milestone 7):* posts only a creator's subscribers can see. Free at first. | — |
| **Creator membership** | *Later (Phase 3):* a paid subscription to one creator, with benefits the creator defines. | — |
| **Platform membership** | *Later (Phase 4):* a subscription to Filmera as a whole, with benefits the platform curates. | — |
| **Reward campaign** | *Later (Phase 6):* a campaign where supporters back a film in exchange for defined, non-financial rewards. Never equity, profit share or repayment. | — |

## Deprecated terms (FilmXFund)

Kept so older tickets and decisions can be read; the code for them was removed on 2026-12-02. Do not use them for new work
([ADR 0007](decisions/0007-pivot-to-film-social-video-platform.md)).

| Term | Was | In code / data |
| --- | --- | --- |
| **Portal** | One of two separate products, Investor or Partner, each with its own app and accounts. Replaced by one app ([ADR 0008](decisions/0008-one-app-and-admin-panel.md)). | `user_type`: `investor` \| `partner` |
| **Investor** | A person investing in film proposals. | `investor_users` still holds every account until it is renamed (OQ-014) |
| **Partner** | A filmmaker proposing films for funding. | Removed |
| **Organization** | The legal entity a partner acted for. | Removed |
| **KYC**, **verification case**, **verification document** | Verification of a partner's organization. | Removed |
| **Film proposal**, **fundraising**, **funding target**, **investment**, **projection** | The film-financing model. | Never built |
| **On-call API** | Token-protected staff endpoints. To be replaced by the admin panel. | Removed |
