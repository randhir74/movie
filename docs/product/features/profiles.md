# Profiles

| | |
| --- | --- |
| **Status** | Proposed |
| **Surfaces** | Filmera app |
| **Last reviewed** | 2026-12-02 |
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

```
Sign up (verified contact) ─▶ Choose name and username ─▶ Home feed
                                                            │
                         Creator application approved ─▶ Creator profile becomes available
```

## 4. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| PROF-001 | After the first login, a new user sets a display name and a unique username before using the app. | Proposed |
| PROF-002 | A user can edit their profile photo, display name, username and bio. | Proposed |
| PROF-003 | A profile shows the number of followers and accounts followed. | Proposed |
| PROF-004 | A user can see the list of videos they saved; only they can see it. | Proposed |
| PROF-005 | An approved creator has a public creator profile showing their creator category, professional bio, showreel, published videos and external links (Instagram, YouTube, portfolio site). | Proposed |
| PROF-006 | A creator profile is reachable from every video the creator published and from search. | Proposed |
| PROF-007 | Only published videos appear on a creator profile; drafts, unpublished and removed videos never do. | Proposed |

## 5. Business rules

- **Usernames are unique** across Filmera. Allowed characters and length are to be set in the V1
  PRD.
- **No verified badge by default.** Approval as a creator does not add a "verified" mark
  (principle 3 in the [overview](../overview.md)).
- **Phase 2** adds experience, project credits, skills, collaboration options and portfolios.

## 6. Screens

| Screen | State |
| --- | --- |
| Choose name and username (first login) | Not designed |
| Own profile and edit profile | Not designed |
| Creator profile (public) | Not designed |
| Saved videos | Not designed |

## 7. Implementation status

Not started. The investor signup step (`POST /api/investor/user`, first and last name) is the closest
existing code and does not cover usernames or profiles.
