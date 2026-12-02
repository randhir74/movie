# Administration and moderation

| | |
| --- | --- |
| **Status** | Proposed |
| **Surfaces** | Admin panel (internal) |
| **Last reviewed** | 2026-12-02 |
| **Related** | [Creator onboarding](creator-onboarding.md) · [Social engagement](social-engagement.md) · [ADR 0008](../decisions/0008-one-app-and-admin-panel.md) · blueprint §4.6 |

## 1. Overview

The platform team needs an internal admin panel from the first release, even a basic one, to review
creator applications, handle reports, remove content and suspend accounts. It replaces the
token-protected on-call API.

## 2. User stories

- As the **platform team**, I want a queue of creator applications with everything needed to decide.
- As the **platform team**, I want a queue of reported videos and comments, with the reports'
  reasons, so I can remove content or dismiss the report.
- As the **platform team**, I want to suspend an account that breaks the rules.

## 3. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| ADM-001 | Only platform team accounts can sign in to the admin panel. Each action records which team member took it and when. | Proposed |
| ADM-002 | The admin panel lists creator applications by status, oldest first, and lets a team member approve, reject or request changes ([CRE-005](creator-onboarding.md)). | Proposed |
| ADM-003 | A team member can remove a video, with a reason the creator sees; it moves to `REMOVED` ([VID-009](videos.md)). | Proposed |
| ADM-004 | The admin panel lists open reports, grouped by the reported video or comment, with each report's reason and count. | Proposed |
| ADM-005 | A team member can mark a report actioned (content removed or account action taken) or dismissed. | Proposed |
| ADM-006 | A team member can remove a comment. | Proposed |
| ADM-007 | A team member can suspend and reinstate an account, with a reason. A suspended user cannot log in (AUTH-011) and their videos are hidden. | Proposed |
| ADM-008 | A team member can remove creator privileges ([CRE-010](creator-onboarding.md)). | Proposed |
| ADM-009 | The admin panel shows a simple dashboard: applications waiting, open reports, new users and videos published in the last 7 days. | Proposed |

## 4. Business rules

- **Copyright complaints** need a defined process (intake, takedown, counter-notice, repeat
  infringers). Its design needs legal advice and is part of the V1 PRD.
- **Managing content categories and featuring creators and videos** are in the blueprint's admin
  list; they are not in the V1 checklist and come after V1 unless the PRD adds them.

## 5. Screens

| Screen | State |
| --- | --- |
| Sign-in | Not designed |
| Dashboard | Not designed |
| Creator application queue and review | Not designed |
| Report queue | Not designed |
| User detail (suspend, reinstate, remove creator privileges) | Not designed |

## 6. Implementation status

Not started. The old on-call API was removed with the features it served.
