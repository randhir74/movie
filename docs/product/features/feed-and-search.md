# Feed and search

| | |
| --- | --- |
| **Status** | Proposed |
| **Surfaces** | Filmera app |
| **Last reviewed** | 2026-12-02 |
| **Related** | [Videos](videos.md) · [Social engagement](social-engagement.md) · blueprint §4.4 |

## 1. Overview

The home feed is how viewers discover creators and videos. V1 starts simple: recent videos, popular
videos, videos from followed creators, categories and basic trending. A machine-learning
recommendation system waits until there is enough real viewing data.

## 2. User stories

- As a **viewer**, I want a home feed that mixes new videos, popular ones and the creators I follow.
- As a **viewer**, I want to browse by category (for example short films or acting reels).
- As a **viewer**, I want to search for a creator or a video by name.
- As a **new creator**, I want a fair chance of being seen even without followers.

## 3. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| FEED-001 | The home feed combines recent videos from approved creators, popular videos, and videos from creators the user follows. | Proposed |
| FEED-002 | The feed only ever shows published videos with processing `READY`, visibility public, from creators whose accounts are active. | Proposed |
| FEED-003 | A user can browse videos by content type. | Proposed |
| FEED-004 | A trending section ranks recent videos by engagement (views, likes, saves, shares) over a recent window; the window and weights are set in the V1 PRD. | Proposed |
| FEED-005 | A user can search creators by name and username, and videos by title. Results never include unpublished, removed or unlisted videos. | Proposed |
| FEED-006 | The feed reserves room for recent videos from new creators, so it is not filled only by already-popular accounts. | Proposed |
| FEED-007 | A signed-in user who follows no one still gets a full feed of recent and popular videos. | Proposed |

## 4. Business rules

- **No ML recommendations in V1.** Later ranking may use watch duration, completion rate, likes,
  shares, saves, follows after watching and negative feedback (blueprint §4.4).
- **Fair discovery.** New creators get a reasonable chance to be discovered (principle 2 in the
  [overview](../overview.md)).
- **Logged-out browsing** is open ([OQ-022](../open-questions.md)).

## 5. Screens

| Screen | State |
| --- | --- |
| Home feed | Not designed |
| Category pages | Not designed |
| Search and results | Not designed |

## 6. Implementation status

Not started.
