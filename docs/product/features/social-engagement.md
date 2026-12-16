# Social engagement

| | |
| --- | --- |
| **Status** | Proposed |
| **Surfaces** | Filmera app |
| **Last reviewed** | 2026-12-02 |
| **Related** | [Videos](videos.md) · [Profiles](profiles.md) · [Administration and moderation](administration-and-moderation.md) · blueprint §4.3 |

## 1. Overview

Viewers build relationships with creators and react to their work: following, liking, commenting,
saving and sharing. Anyone can report inappropriate content for the platform team to review.

## 2. User stories

- As a **viewer**, I want to follow creators so their new videos reach me.
- As a **viewer**, I want to like, comment on, save and share videos.
- As a **viewer**, I want to report a video or comment that breaks the rules.
- As a **creator**, I want to see who follows me and what people say about my work.

## 3. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| SOC-001 | A signed-in user can follow and unfollow a creator. A user cannot follow themselves. | Proposed |
| SOC-002 | A signed-in user can like a published video once and remove their like. The video shows its like count. | Proposed |
| SOC-003 | A signed-in user can comment on a published video. Comments show newest first with the author's name and username. | Proposed |
| SOC-004 | A user can delete their own comment; the creator of a video can delete any comment on it. | Proposed |
| SOC-005 | A signed-in user can save a published video and remove it from their saved videos ([PROF-004](profiles.md)). | Proposed |
| SOC-006 | Anyone can share a video by copying its link or using the device's share sheet. | Proposed |
| SOC-007 | A signed-in user can report a video or a comment with a reason from a fixed list; the report goes to the platform team ([ADM-004](administration-and-moderation.md)). | Proposed |
| SOC-008 | Likes, comments, saves and follows on a video that is unpublished or removed are hidden, and restored if it is published again. | Proposed |
| SOC-009 | A creator is notified in-app of new followers and new comments on their videos. | Proposed |

## 4. Business rules

- **Signed in to interact.** Watching may be open to visitors ([OQ-022](../open-questions.md));
  liking, commenting, saving, following and reporting always need an account.
- **Report reasons** (for example spam, harassment, nudity, violence, copyright) are set in the V1
  PRD with the moderation policy.

## 5. Screens

| Screen | State |
| --- | --- |
| Engagement bar on the watch page (like, comment, save, share, report) | Not designed |
| Comments | Not designed |
| Followers / following lists | Not designed |
| Notifications | Not designed |

## 6. Implementation status

Not started.
