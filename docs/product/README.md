# Filmera — Product Documentation

The single source of truth for **what** Filmera does and **why**. Engineering docs (how it is
built) live next to the code in `backend/` and `frontend/`.

Filmera is a working name ([OQ-020](open-questions.md)). The product was previously FilmXFund, a
film-financing marketplace; it changed direction on 2026-12-02
([ADR 0007](decisions/0007-pivot-to-film-social-video-platform.md)).

| | |
| --- | --- |
| **Owner** | Product team |
| **Last reviewed** | 2026-12-02 |
| **Maintained with** | the `product-docs` skill (`.claude/skills/product-docs/SKILL.md`) |

## Document map

| Document | What it answers | Status |
| --- | --- | --- |
| [Product blueprint](filmera_product_blueprint.md) | The full vision, phases, business model, risks and launch strategy (source document) | Reference |
| [Product overview](overview.md) | What we are building, for whom, the principles, delivery milestones, roadmap and V1 scope | Current |
| [Business model](business-model.md) | The strategic bet, moat and monetisation, the Author → Creator → Verified Pro ladder, and how Verified Pro is granted | Proposed |
| [Glossary](glossary.md) | Shared vocabulary — use these terms in code, UI and docs | Current |
| [System overview](system-overview.md) | The app, the admin panel, the API and how they fit together | Current |
| [Data model](data-model.md) | Core entities, their statuses and lifecycles | Current |
| **Feature specifications (V1: milestones 1–4)** | | |
| [Authentication](features/authentication.md) | Login, signup and contacts | API: Live (old two-portal model) · single-app model Proposed |
| [Profiles](features/profiles.md) | User and creator profiles | Proposed |
| [Creator onboarding](features/creator-onboarding.md) | Applying for creator privileges and the review of applications | Proposed |
| [Videos](features/videos.md) | Upload, processing, metadata, publishing and playback | Proposed |
| [Social engagement](features/social-engagement.md) | Follow, like, comment, save, share, report | Proposed |
| [Feed and search](features/feed-and-search.md) | Home feed, discovery and search | Proposed |
| [Administration and moderation](features/administration-and-moderation.md) | The admin panel: applications, reports, removals, suspensions | Proposed |
| **Feature specifications (after V1)** | | |
| [Talent discovery](features/talent-discovery.md) | Professional profiles, talent search and opportunity inquiries (milestone 5) | Proposed |
| [Casting and hiring](features/casting-and-hiring.md) | Verified hirers, casting calls, video auditions, the Filmera Pro hirer surface and trust & safety | Proposed |
| [Messaging](features/messaging.md) | Real-time one-to-one messages and message requests (milestone 6) | Proposed |
| **Deprecated (FilmXFund)** | | |
| [Partner onboarding: organization & KYC](features/partner-onboarding.md) | Partner organizations and their KYC | Deprecated |
| [Film proposals](features/film-proposals.md) | Partners proposing films for funding | Deprecated |
| [Investor discovery & investment](features/investor-discovery-and-investment.md) | Investors browsing proposals and investing | Deprecated |
| **Decisions & tracking** | | |
| [Decision records](decisions/) | Significant product decisions and their reasoning | — |
| [Competitor teardown](competitor-teardown.md) | Evidence-based comparison vs casting platforms (Talentrack, LetsFAME, …) | Research |
| [Open questions](open-questions.md) | Unresolved product questions, with owners | Living |
| [Changelog](CHANGELOG.md) | What changed in these documents, and when | Living |

## Status vocabulary

Every feature and requirement carries one status. Only these values are used.

| Status | Meaning |
| --- | --- |
| **Live** | Built end to end (API + UI) and verified against the code. |
| **In development** | Being built; parts exist in code but it is not usable end to end. |
| **Planned** | Agreed and specified; no implementation yet. |
| **Proposed** | Suggested; not yet agreed. Needs a decision. All V1 requirements are Proposed until the V1 PRD is signed off. |
| **Deprecated** | Kept for history; no longer part of the product. |

## Requirement IDs

Requirements are numbered `<AREA>-<NNN>` (for example `AUTH-004`, `VID-002`). IDs are permanent:
when a requirement is removed it is marked **Deprecated**, never renumbered or reused, so tickets,
pull requests and tests can reference them reliably.

| Prefix | Area |
| --- | --- |
| `AUTH` | Authentication and signup |
| `PROF` | User and creator profiles |
| `CRE` | Creator onboarding and approval |
| `VID` | Video upload, processing, publishing and playback |
| `SOC` | Social engagement |
| `FEED` | Feed, discovery and search |
| `ADM` | Administration and moderation |
| `TAL` | Talent discovery and opportunity inquiries |
| `MSG` | Messaging |
| `PLAT` | Cross-cutting platform requirements |
| `ORG` | *Deprecated:* partner organization and KYC |
| `PROP` | *Deprecated:* film proposals |
| `INV` | *Deprecated:* investor discovery and investment |

## How to change these documents

1. Edit the relevant feature spec; never describe behaviour only in a chat or ticket.
2. Update the requirement's **Status** and, if it is now built, the **Implementation** notes.
3. Record significant choices as a new [decision record](decisions/).
4. Add an entry to the [changelog](CHANGELOG.md).

Claude Code follows these steps automatically through the `product-docs` skill.
