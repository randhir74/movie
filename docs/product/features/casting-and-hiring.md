# Casting and hiring

| | |
| --- | --- |
| **Status** | Proposed |
| **Surfaces** | Filmera app (talent) · Filmera Pro web (hirers) |
| **Last reviewed** | 2026-12-11 |
| **Related** | [Business model](../business-model.md) · [Talent discovery](talent-discovery.md) · [Competitor teardown](../competitor-teardown.md) · [Administration & moderation](administration-and-moderation.md) |

The paid, two-sided hiring layer — the "LinkedIn/casting" half of Filmera and the main monetisation
path. **Verified hirers** (casting directors, producers, directors, production houses) post casting calls
and discover talent; **talent** submit video auditions and get contacted. It is built on the **same graph**
as the social app: a person's living content and portfolio *is* their profile, so a hirer evaluates an
active, proven creator — not a cold résumé. New requirement-area prefix: **CAST**.

## 1. Roles
- **Hirer** — a new **verified account type**, separate from Author / Creator / Verified Pro. A hirer must
  be verified as a genuine casting/production entity **before** posting calls, viewing private auditions, or
  contacting talent. (See [Glossary](../glossary.md).)

## 2. User stories
- As a **verified hirer**, I post a casting call with role, craft, requirements and deadline.
- As **talent**, I submit a video audition/self-tape to a call; it is private to that call's hirer.
- As a **hirer**, I search/browse an opt-in talent pool by craft, location and attributes, and shortlist.
- As **talent**, I control who can see my auditions, can withdraw, and my contact is hidden until I accept.
- As a **hirer**, I shortlist, message (gated) and record outcomes; I pay to post calls / unlock access.

## 3. Requirements (Proposed)

| ID | Requirement | Status |
| --- | --- | --- |
| CAST-001 | A **Hirer** account type exists with its own verification (credits, company, references) required before any hiring action. | Proposed |
| CAST-002 | A verified hirer can post a **casting call** (role, craft, requirements, location, deadline, paid/unpaid). | Proposed |
| CAST-003 | Talent can submit a **video audition** to an open call; it is visible **only** to that call's hirer. | Proposed |
| CAST-004 | A hirer can browse/search an **opt-in talent pool** by craft, location and attributes; talent choose whether to be discoverable. | Proposed |
| CAST-005 | Talent **control audition visibility** and can withdraw; contact details are not shown until the talent accepts an inquiry. | Proposed |
| CAST-006 | A hirer can shortlist, message (gated via [Messaging](messaging.md)) and record outcomes on applicants. | Proposed |
| CAST-007 | **Report/block** on both sides; auditions involving **minors** get extra protection (parental consent, restricted visibility). | Proposed |
| CAST-008 | **Monetisation**: hirers pay to post calls / unlock talent access / contact. First wedge TBD ([OQ-029](../open-questions.md)). | Proposed |
| CAST-009 | The hiring surface (post calls, search, applicants) is shown **only to verified hirers** — on Filmera Pro web and a gated in-app section — and is hidden from normal users, creators and Verified Pros. | Proposed |

## 4. Trust & safety (core, not optional)
A platform where aspiring actors upload private audition videos that "producers" can watch is a magnet for
fake producers, scams and predators if hirers are not verified. This is the single biggest risk in the space
and a reputation-ending one, especially in India. Therefore:
- **Hirer verification is mandatory** before access to private auditions or contact.
- **Talent consent & control:** visibility settings, withdraw, report/block, and **no contact exposed until
  the talent accepts**.
- **Minors:** extra safeguards (parental consent, restricted visibility, stricter review).
- Treated as a **differentiator**: "a safe, verified casting space" is exactly the trust the informal
  WhatsApp/DM casting world lacks.

## 5. Surfaces (one graph, two doors)
- **Talent** (submit auditions, answer calls, set discoverability) → inside the **Filmera app**; talent never
  leave the product.
- **Hirers** (post calls, search, manage applicants, pay) → **Filmera Pro web** (primary; desktop, bulk,
  workflow-heavy) plus a gated in-app section. Same identity graph, one brand.

## 6. Why Filmera can win (the wedge)
Competitors (Talentrack, LetsFAME, Castkro, Kinosphere, Movie Audition; globally Backstage, Mandy, Casting
Networks) are largely **standalone casting databases** — talent acquired cold, dead between castings. Filmera's
content app is the **talent funnel** (lower supply acquisition cost), talent are **active with living
portfolios** (richer evaluation and retention), and **verified-hirer trust/safety** is a moat. See the
[competitor teardown](../competitor-teardown.md) to turn this belief into evidence.

## 7. Open questions
[OQ-029](../open-questions.md) monetisation wedge; OQ-031 hirer verification standard; OQ-032 minors policy.

## 8. Implementation status
Not started. Sits after the core content/social loop (milestones 1–4), but a **minimal** version
(post a call → submit an audition → verified hirer reviews) should be pulled earlier per
[business-model §10](../business-model.md), since it is the moat and the money.
