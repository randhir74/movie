# Talent discovery

| | |
| --- | --- |
| **Status** | Proposed (milestone 5, [ADR 0009](../decisions/0009-delivery-milestones-and-professional-model.md)) |
| **Surfaces** | Filmera app |
| **Last reviewed** | 2026-12-02 |
| **Related** | [Profiles](profiles.md) · [Creator onboarding](creator-onboarding.md) · [Messaging](messaging.md) · [Administration and moderation](administration-and-moderation.md) |

## 1. Overview

A creator's profile is both a social profile and a professional portfolio. Directors, casting
directors and other professionals search for creators by category and city, review their work, and
send an **opportunity inquiry**. This is what makes Filmera a place to get hired, not just another
place to upload videos.

Professionals are not a separate account type: they are creators whose category is, for example,
director or casting director ([ADR 0009](../decisions/0009-delivery-milestones-and-professional-model.md)).

## 2. User stories

- As a **director**, I want to find dancers in Mumbai who are open to work and watch their showreels.
- As an **actor**, I want my profile to show my credits, skills and showreel so professionals can
  judge my work.
- As an **actor**, I want to accept or decline opportunities without exposing my phone number to
  everyone.

## 3. Flow

```
Professional ─▶ Talent search (category, city, language, open to opportunities)
                     │
              Creator profile (credits, skills, showreel, videos)
                     │
              Contact for opportunity ─▶ Opportunity inquiry ─▶ Creator accepts or declines
                                                                       │
                                                  accepted: the two can talk (OQ-024, then Messaging)
```

## 4. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| TAL-001 | A creator can add professional details to their profile: skills, languages, city, and credits (project name, role, year). | Proposed |
| TAL-002 | A creator can mark themselves **open to opportunities**, and turn it off; their profile shows it. | Proposed |
| TAL-003 | Talent search filters creators by category, city, language and open to opportunities. Each result shows photo, name, username, category, city and a link to the showreel. | Proposed |
| TAL-004 | A creator profile that is open to opportunities shows a "Contact for opportunity" action. | Proposed |
| TAL-005 | An opportunity inquiry holds a project title, the role or category sought, a description, a location and optional dates. | Proposed |
| TAL-006 | Who may send opportunity inquiries is set by [OQ-023](../open-questions.md) (recommended: approved creators only). | Proposed |
| TAL-007 | A sender can send at most **20** opportunity inquiries a day. | Proposed |
| TAL-008 | The receiving creator sees their inquiries in one list, newest first, and can accept or decline each. The sender sees the outcome; a decline needs no reason. | Proposed |
| TAL-009 | A creator can report an inquiry; the report goes to the platform team ([ADM-004](administration-and-moderation.md)). | Proposed |

## 5. Business rules

- **Hiring is the core value.** Search and profiles should help a professional judge work quickly:
  showreel and credits first, follower counts last.
- **Contact details stay private by default.** A phone number or email is never shown on a profile.
  How the two sides talk after an inquiry is accepted, before messaging exists, is open
  ([OQ-024](../open-questions.md)).
- **Spam protection** comes from limiting who can send inquiries (OQ-023), a daily limit (TAL-007)
  and reports (TAL-009).
- Whether a creator can have more than one category (an actor who also dances) is open
  ([OQ-025](../open-questions.md)).
- **Later:** public casting calls, saved searches and shortlists.

## 6. Screens

| Screen | State |
| --- | --- |
| Edit professional details | Not designed |
| Talent search and results | Not designed |
| Send opportunity inquiry | Not designed |
| Inquiries list (accept, decline, report) | Not designed |

## 7. Implementation status

Not started.
