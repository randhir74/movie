# Profiles

| | |
| --- | --- |
| **Status** | Milestone 1 (in scope now): Planned · rest Proposed |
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
| PROF-001 | After the first login, a new user completes profile setup before using the app. Name and a unique username are required. | Planned |
| PROF-002 | A user can edit their profile photo, name, username, bio and creator categories. | Planned |
| PROF-003 | A profile shows the number of followers and accounts followed. | Proposed |
| PROF-004 | A user can see the list of videos they saved; only they can see it. | Proposed |
| PROF-005 | An approved creator has a public creator profile showing their creator category, professional bio, showreel, published videos and external links (Instagram, YouTube, portfolio site). | Proposed |
| PROF-006 | A creator profile is reachable from every video the creator published and from search. | Proposed |
| PROF-007 | Only published videos appear on a creator profile; drafts, unpublished and removed videos never do. | Proposed |
| PROF-008 | Creator profile setup also collects one or more creator categories (required), a profile photo, a bio, social media profiles (PROF-015) and work links (PROF-016). Completing it submits the creator application ([CRE-011](creator-onboarding.md)). | Planned |
| PROF-009 | A creator chooses **at most 3** categories. | Proposed |
| PROF-010 | A username is 3–30 characters: lowercase letters, digits, `.` and `_`. It is unique, compared case-insensitively. The setup screen says whether a username is free before submitting. | Proposed |
| PROF-011 | A bio is at most 300 characters. | Proposed |
| PROF-012 | A profile photo is a JPEG, PNG or WebP of at most 5 MB, shown cropped to a square. It is optional at setup. | Proposed |
| PROF-013 | A user has a profile page showing photo, name, username, categories and bio. Until the creator is approved, the owner sees it marked "Under review". | Planned |
| PROF-014 | Other users can see a creator's profile only once the creator is approved. | Proposed |
| PROF-015 | Creator profile setup lets the creator add the social media profiles they use, each as a platform (Instagram, YouTube, Facebook, X, LinkedIn or Other) and a link. They can add several. | Planned |
| PROF-016 | Creator profile setup lets the creator add several links to videos of their best work, each with an optional title. | Planned |
| PROF-017 | A creator adds at most **6** social media profiles and at most **5** work links. Every link must be a valid `https` URL. | Proposed |
| PROF-018 | A creator must add at least one social media profile or one work link, so the platform team has something to review. | Proposed |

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

Not started. The investor signup step (`POST /api/investor/user`, first and last name) is the closest
existing code and does not cover usernames or profiles.
