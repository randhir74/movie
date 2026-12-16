# Creator onboarding

| | |
| --- | --- |
| **Status** | Proposed |
| **Surfaces** | Filmera app (apply) · Admin panel (review) |
| **Last reviewed** | 2026-12-04 |
| **Related** | [Profiles](profiles.md) · [Administration and moderation](administration-and-moderation.md) · [Data model §2.2](../data-model.md) · blueprint §3 |

## 1. Overview

Anyone can register and watch. Publishing is open only to **approved creators**, so the feed stays
relevant to film and entertainment. A user applies for creator privileges with their category,
bio, links and work samples; the platform team reviews the application and approves it, rejects it,
or asks for more information.

Approval means Filmera has accepted the user as a creator. It is **not identity verification**
(blueprint §3.4).

## 2. User stories

- As an **aspiring actor**, I want to apply as a creator with my reel even though I have few
  followers elsewhere.
- As an **applicant**, I want to know where my application stands and, if it is returned, exactly
  what to change.
- As the **platform team**, I want every application to have what I need to judge it in one place.

## 3. Flow

```
Signed-in user ─▶ Apply as a creator ─▶ Category, bio, links, work samples ─▶ SUBMITTED
                                                                                │
                                                            Platform team reviews (admin panel)
                                                                                │
                         ┌──────────────────────────────┬───────────────────────┴────────┐
                     APPROVED                    CHANGES_REQUESTED                   REJECTED
                         │                              │                                │
         Creator privileges; creator profile    Applicant edits and resubmits    Reason shown
```

## 4. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| CRE-001 | Any signed-in user without creator privileges can start a creator application. | Proposed |
| CRE-002 | An application collects: one or more creator categories (from the launch list), bio and experience, social media profiles and links to their best work ([PROF-015–018](profiles.md)), and an optional introduction video. Full name, username and photo come from the profile. | Planned |
| CRE-003 | A user has at most one application in `SUBMITTED` or `CHANGES_REQUESTED` at a time. | Proposed |
| CRE-004 | The applicant can see their application's status at any time. | Proposed |
| CRE-005 | The platform team can approve, reject or request changes. Rejecting and requesting changes always include a reason, which the applicant sees. | Proposed |
| CRE-006 | When the applicant edits an application in `CHANGES_REQUESTED` and resubmits it, it returns to `SUBMITTED`. | Proposed |
| CRE-007 | Approval grants creator privileges immediately: the user can upload and publish videos and has a creator profile ([PROF-005](profiles.md)). | Proposed |
| CRE-008 | No follower count or follower threshold is asked for or used in the decision. | Proposed |
| CRE-009 | The applicant is notified when their application is decided. The channel (in-app, email) is set in the V1 PRD. | Proposed |
| CRE-010 | The platform team can remove creator privileges from an account; its published videos are then unpublished. | Proposed |
| CRE-011 | A person can sign up directly as a creator: completing profile setup on first login ([PROF-008](profiles.md)) submits their creator application with status `SUBMITTED`. | In development (API and UI built; testing) |
| CRE-012 | Until their application is approved, a creator sees that their profile is under review and cannot publish. | In development (API and UI built; testing) |

## 5. Business rules

- **Manual review.** The platform team judges each application from the applicant's work and
  social media handles, then approves or rejects it
  ([ADR 0009](../decisions/0009-delivery-milestones-and-professional-model.md)).
- **Professionals apply the same way.** Directors, casting directors and producers are creators in
  a professional category; there is no separate professional account.
- **Review criteria** (blueprint §3.3): authenticity, portfolio quality, relevance to film and
  entertainment, originality and ownership rights, professional conduct, content suitability.
- **Don't shut out emerging talent.** A strong portfolio outweighs an existing audience.
- **Identity verification** may be required in some cases (blueprint §3.2); when, and how, is open
  ([OQ-016](../open-questions.md)).
- **Launch categories** include acting, dancing, comedy and storytelling, plus professional
  categories such as director and casting director; the full list is open
  ([OQ-012](../open-questions.md)).
- **Re-applying after rejection** is open ([OQ-021](../open-questions.md)).

## 6. Screens

| Screen | Surface | State |
| --- | --- | --- |
| Apply as a creator (form) | App | Not designed |
| Application status (submitted, changes requested with reason, approved, rejected with reason) | App | Not designed |
| Application queue and review | Admin panel | Not designed |

## 7. Implementation status

Applying is built in the API (2026-12-04); reviewing applications comes with the admin panel in
milestone 2.

| Area | State |
| --- | --- |
| Apply ("Submit for review") | `POST /api/creators`: categories, social profiles and work links in one request, stored in one transaction with status `SUBMITTED`. Needs profile setup step 1 first. |
| Edit | `PUT /api/creators/me` replaces categories; `POST`/`PUT`/`DELETE /api/creators/me/social-profiles[/:id]` and `/api/creators/me/work-links[/:id]`. Limits and the "at least one link" rule are enforced; an application in `CHANGES_REQUESTED` returns to `SUBMITTED` when edited. |
| Categories | `GET /api/categories`; the 12 launch categories are added on startup if missing. |
| Not built | Review by the platform team (CRE-005), notifications (CRE-009), removing privileges (CRE-010). |
