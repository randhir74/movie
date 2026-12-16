# Film proposals

| | |
| --- | --- |
| **Status** | Deprecated |
| **Portals** | Partner (create and manage) · Investor (view, once approved) |
| **Last reviewed** | 2026-12-02 |
| **Related** | [Partner onboarding](partner-onboarding.md) · [Investor discovery & investment](investor-discovery-and-investment.md) |

> **Deprecated 2026-12-02.** Filmera no longer raises money for films or offers financial returns. Reward-based film
> campaigns with non-financial rewards are a later phase (Phase 6), to be specified separately
> ([ADR 0007](../decisions/0007-pivot-to-film-social-video-platform.md)). This spec is kept for
> history; its requirement IDs are never reused.

## 1. Overview

A **film proposal** is how a partner pitches a film for funding. The partner prepares it in the
partner portal, submits it for review, and — once FilmXFund approves it — it can open for
fundraising and become visible to investors.

Review status and fundraising status are always shown separately and explicitly, so nobody
mistakes a proposal under review for an open investment opportunity.

## 2. User stories

- As a **partner**, I want to draft a proposal over several sessions and submit it when it is ready.
- As a **partner**, I want to know where my proposal is in review and what I need to change.
- As **operations**, I want to request changes or approve/reject a proposal with a reason.
- As an **investor**, I want to see only proposals that have passed review.

## 3. Proposal content

| Section | Fields |
| --- | --- |
| Basics | Title, genre(s), language(s), logline, synopsis |
| Team | Director, producers, key cast and crew (as available) |
| Budget | Total budget (INR), funding target (INR), budget breakdown |
| Use of funds | How the raised money will be spent, by category |
| Terms | Investment terms offered to investors; any projections, clearly labelled as projections |
| Risks | Key risks, written by the partner and reviewed by FilmXFund |
| Documents | Pitch deck, budget sheet, agreements, rights documents |
| Media | Poster / key art, stills (optional) |

## 4. Lifecycle

```
Draft ─▶ Submitted ─▶ Under review ─┬─▶ Approved ─▶ Fundraising ─┬─▶ Funded
   ▲                                │                             └─▶ Closed (window ended)
   └──── Changes requested ◀────────┤
                                    └─▶ Rejected
```

| Status | Meaning | Who moves it | Visible to investors? |
| --- | --- | --- | --- |
| Draft | Being written | Partner | No |
| Submitted | Sent for review, not yet picked up | Partner | No |
| Under review | FilmXFund is reviewing | Operations | No |
| Changes requested | Partner must update and resubmit; reason given | Operations | No |
| Approved | Passed review; fundraising not yet open | Operations | Proposed: listed as "Opening soon" — [OQ-006](../open-questions.md) |
| Fundraising | Accepting investments | Partner opens / Operations opens (TBD) | Yes |
| Funded | Funding target reached | System | Yes |
| Closed | Fundraising window ended without reaching target, or withdrawn | System / Operations | Yes (read-only) |
| Rejected | Not accepted; reason given | Operations | No |

## 5. Requirements

| ID | Requirement | Status |
| --- | --- | --- |
| PROP-001 | A partner can create, edit and save a proposal as a draft at any time, regardless of KYC status. | Deprecated |
| PROP-002 | Submitting validates that all required sections are complete and lists what is missing. | Deprecated |
| PROP-003 | Every proposal belongs to the partner's organization. | Deprecated |
| PROP-004 | A proposal can move to **Fundraising** only when it is **Approved** and the organization's KYC is **VERIFIED**. | Deprecated |
| PROP-005 | "Changes requested" and "Rejected" always include written feedback shown to the partner. | Deprecated |
| PROP-006 | A proposal's full status history (who, what, when) is kept and shown to the partner. | Deprecated |
| PROP-007 | Once submitted, a proposal is read-only for the partner until changes are requested. | Deprecated |
| PROP-008 | All amounts are in INR and displayed with Indian grouping (₹4,20,00,000 or ₹4.20 Cr). | Deprecated |
| PROP-009 | Projections are labelled as projections wherever they appear; no proposal may state or imply guaranteed returns. | Deprecated |

## 6. Open points

See [OQ-006](../open-questions.md) (are Approved proposals visible before fundraising?) and
[OQ-007](../open-questions.md) (who opens fundraising, and how long the window is).
