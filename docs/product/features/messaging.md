# Messaging

| | |
| --- | --- |
| **Status** | Proposed (milestone 6, [ADR 0009](../decisions/0009-delivery-milestones-and-professional-model.md)) |
| **Surfaces** | Filmera app · Admin panel (reports) |
| **Last reviewed** | 2026-12-02 |
| **Related** | [Talent discovery](talent-discovery.md) · [Social engagement](social-engagement.md) · [Administration and moderation](administration-and-moderation.md) |

## 1. Overview

Users talk to each other one to one: fans with creators, creators with each other, and
professionals with talent after an opportunity inquiry. Messages arrive in real time. Because open
messaging attracts spam and abuse, a first message from someone the receiver doesn't know arrives
as a **message request** that the receiver accepts or declines.

## 2. User stories

- As a **creator**, I want messages from strangers kept apart from conversations I've accepted.
- As an **actor**, I want an accepted opportunity inquiry to turn into a conversation.
- As any **user**, I want to block someone so they can't message me again.

## 3. Flow

```
Sender writes first message
        │
  receiver follows sender, or an inquiry between them was accepted?
        ├── yes ─▶ conversation
        └── no  ─▶ message request ─▶ receiver accepts ─▶ conversation
                                      receiver declines ─▶ closed, sender can't resend
```

## 4. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| MSG-001 | A signed-in user can send one-to-one text messages. An online receiver sees a new message without refreshing. | Planned |
| MSG-002 | A first message to someone who doesn't follow the sender arrives as a message request; the sender cannot send more until it is accepted. | Proposed |
| MSG-003 | The receiver can accept or decline a message request. After a decline the sender cannot send another request to them. | Proposed |
| MSG-004 | Accepting an opportunity inquiry ([TAL-008](talent-discovery.md)) opens a conversation between the two creators. | Proposed |
| MSG-005 | A user can block another user. A blocked user cannot message them, and existing conversations are hidden for the blocker. | Proposed |
| MSG-006 | A user can report a message or a conversation; the report goes to the platform team. | Proposed |
| MSG-007 | The conversation list shows the latest message and an unread count per conversation. | Proposed |
| MSG-008 | A user can see their conversation history after logging in on another device. | Proposed |

## 5. Business rules

- **Real time over WebSockets** ([ADR 0009](../decisions/0009-delivery-milestones-and-professional-model.md)).
  Messages are stored in the database first, then pushed; a receiver who is offline sees them on
  their next visit.
- **Creators can message any user,** including viewers
  ([ADR 0010](../decisions/0010-creator-signup-and-milestone-1-scope.md)); message requests still
  apply to first messages.
- **Text only** at first. Photos, videos and voice notes come later.
- **Group chats** are not planned.

## 6. Screens

| Screen | State |
| --- | --- |
| Conversation list (with requests tab) | Not designed |
| Conversation | Not designed |
| Block and report | Not designed |

## 7. Implementation status

Not started.
