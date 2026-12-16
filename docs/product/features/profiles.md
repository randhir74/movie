# Profiles

| | |
| --- | --- |
| **Status** | Milestone 1 (in scope now): Planned · rest Proposed |
| **Surfaces** | Filmera app |
| **Last reviewed** | 2026-12-04 |
| **Related** | [Authentication](authentication.md) · [Creator onboarding](creator-onboarding.md) · [ADR 0008](../decisions/0008-one-app-and-admin-panel.md) |

## 1. Overview

Every user has a profile: how they appear to others when they comment, follow or are searched for.
Approved creators also get a **creator profile**, their public page for showing work and building
an audience. Professional portfolios and credits come in Phase 2.

## 2. User stories

- As a **new user**, I want to pick a name and username so others recognise me.
- As a **viewer**, I want to see the videos I saved and the creators I follow.
- As a **creator**, I want a profile that shows my category, my bio, my showreel and my videos,
  so people who discover me can see my work.
- As a **viewer**, I want to open a creator's profile from any of their videos.

## 3. Flow

Milestone 1, creator signup ([ADR 0010](../decisions/0010-creator-signup-and-milestone-1-scope.md)):

```
Mobile number ─▶ one-time code ─▶ first login? ── no ──▶ own profile page
                                       │
                                      yes
                                       ▼
        Profile setup: name, username, categories, photo, bio  (submits the creator application)
                                       │
                                       ▼
                 Own profile page, marked "Under review" until approved (milestone 2)
```

## 4. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| PROF-001 | After the first login, a new user completes profile setup before using the app. Name and a unique username are required. | In development (API and UI built; testing) |
| PROF-002 | A user can edit their profile photo, name, username, bio and creator categories. | In development (API and UI built; testing) |
| PROF-003 | A profile shows the number of followers and accounts followed. | Proposed |
| PROF-004 | A user can see the list of videos they saved; only they can see it. | Proposed |
| PROF-005 | An approved creator has a public creator profile showing their creator category, professional bio, showreel, published videos and external links (Instagram, YouTube, portfolio site). | Proposed |
| PROF-006 | A creator profile is reachable from every video the creator published and from search. | Proposed |
| PROF-007 | Only published videos appear on a creator profile; drafts, unpublished and removed videos never do. | Proposed |
| PROF-008 | Creator profile setup also collects one or more creator categories (required), a profile photo, a bio, social media profiles (PROF-015) and work links (PROF-016). Completing it submits the creator application ([CRE-011](creator-onboarding.md)). | In development (API and UI built; testing) |
| PROF-009 | A creator chooses **at most 3** categories. | In development (API and UI built; testing) |
| PROF-010 | A username is 3–30 characters: lowercase letters, digits, `.` and `_`. It is unique, compared case-insensitively. The setup screen says whether a username is free before submitting. | In development (API and UI built; testing) |
| PROF-011 | A bio is at most 300 characters. | In development (API and UI built; testing) |
| PROF-012 | A profile photo is a JPEG, PNG or WebP of at most 5 MB, shown cropped to a square. It is optional at setup. | In development (API and UI built; testing) |
| PROF-013 | A user has a profile page showing photo, name, username, categories and bio. Until the creator is approved, the owner sees it marked "Under review". | In development (API and UI built; testing) |
| PROF-014 | Other users can see a creator's profile only once the creator is approved. | Proposed |
| PROF-015 | Creator profile setup lets the creator add the social media profiles they use, each as a platform (Instagram, YouTube, Facebook, X, LinkedIn or Other) and a link. They can add several. | In development (API and UI built; testing) |
| PROF-016 | Creator profile setup lets the creator add several links to videos of their best work, each with an optional title. | In development (API and UI built; testing) |
| PROF-017 | A creator adds at most **6** social media profiles and at most **5** work links. Every link must be a valid `https` URL. | In development (API and UI built; testing) |
| PROF-018 | A creator must add at least one social media profile or one work link, so the platform team has something to review. | In development (API and UI built; testing) |

## 5. Business rules

- **Usernames are unique** across Filmera (PROF-010).
- **Name, not first and last name.** One name field replaces the investor first/last name step
  (AUTH-020). Real names matter for hiring, so the hint asks for the name people work under.
- **No verified badge by default.** Approval as a creator does not add a "verified" mark
  (principle 3 in the [overview](../overview.md)).
- **Milestone 5** adds professional details (skills, languages, city, credits) and "open to
  opportunities" ([Talent discovery](talent-discovery.md)).

## 6. Screens

| Screen | State |
| --- | --- |
| Profile setup (first login): name, username, categories, photo, bio, social media profiles, work links | Not designed · milestone 1 |
| Own profile page (with "Under review") | Not designed · milestone 1 |
| Edit profile | Not designed · milestone 1 |
| Creator profile (public) | Not designed |
| Saved videos | Not designed |

## 7. Implementation status

Milestone 1 API and web screens built on 2026-12-04 (`frontend/investor_portal`: `/setup`, `/profile`, `/profile/edit`), following the Stitch designs. The API was tested end to end; the screens were checked rendering against the API and still need hands-on testing in a browser.

| Area | State |
| --- | --- |
| Profile setup step 1 | `PUT /api/users/me`: first name (required), last name (optional), username, bio. Also used by edit profile. |
| Username check | `GET /api/users/username-availability?username=` |
| Photo | `POST /api/users/me/photo` (multipart field `photo`); type read from the file content; the previous photo is deleted. Stored on local disk behind a storage interface (S3 or R2 later) and served at `/media`. |
| Own profile page | `GET /api/users/me/profile`: user details plus the creator application with categories, social profiles and work links. |
| Tables | `users`; creator data in `creators`, `creator_social_profiles`, `creator_work_links`, `categories`, `creator_categories` ([data model](../data-model.md)). |
| Not built | Public profiles of other users (PROF-014), followers (PROF-003), saved videos (PROF-004), removing a photo. Uploaded photos are stored as sent, so photo metadata such as GPS location in JPEG files is kept; it should be stripped before launch. |
