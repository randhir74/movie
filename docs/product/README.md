# FilmXFund — Product Documentation

The single source of truth for **what** FilmXFund does and **why**. Engineering docs (how it is
built) live next to the code in `backend/` and `frontend/`.

| | |
| --- | --- |
| **Owner** | Product team |
| **Last reviewed** | 2026-10-23 |
| **Maintained with** | the `product-docs` skill (`.claude/skills/product-docs/SKILL.md`) |

## Document map

| Document | What it answers | Status |
| --- | --- | --- |
| [Product overview](overview.md) | What we are building, for whom, and the principles behind it | Current |
| [Glossary](glossary.md) | Shared vocabulary — use these terms in code, UI and docs | Current |
| [System overview](system-overview.md) | The two portals, the API, and how they fit together | Current |
| [Data model](data-model.md) | Core entities, their statuses and lifecycles | Current |
| **Feature specifications** | | |
| [Authentication](features/authentication.md) | Login, signup and contacts for both portals | API: Live · UI: Live (investor: phone, partner: email) |
| [Partner onboarding: organization & KYC](features/partner-onboarding.md) | Creating the partner's organization and its KYC record | In development |
| [Film proposals](features/film-proposals.md) | Partners proposing films for funding | Planned |
| [Investor discovery & investment](features/investor-discovery-and-investment.md) | Investors browsing proposals and investing | Planned |
| **Decisions & tracking** | | |
| [Decision records](decisions/) | Significant product decisions and their reasoning | — |
| [Open questions](open-questions.md) | Unresolved product questions, with owners | Living |
| [Changelog](CHANGELOG.md) | What changed in these documents, and when | Living |

## Status vocabulary

Every feature and requirement carries one status. Only these values are used.

| Status | Meaning |
| --- | --- |
| **Live** | Built end to end (API + portal UI) and verified against the code. |
| **In development** | Being built; parts exist in code but it is not usable end to end. |
| **Planned** | Agreed and specified; no implementation yet. |
| **Proposed** | Suggested by the product team; not yet agreed. Needs a decision. |
| **Deprecated** | Kept for history; no longer part of the product. |

## Requirement IDs

Requirements are numbered `<AREA>-<NNN>` (for example `AUTH-004`, `ORG-002`). IDs are permanent:
when a requirement is removed it is marked **Deprecated**, never renumbered or reused, so tickets,
pull requests and tests can reference them reliably.

| Prefix | Area |
| --- | --- |
| `AUTH` | Authentication and signup |
| `ORG` | Partner organization and KYC |
| `PROP` | Film proposals |
| `INV` | Investor discovery and investment |
| `PLAT` | Cross-cutting platform requirements |

## How to change these documents

1. Edit the relevant feature spec; never describe behaviour only in a chat or ticket.
2. Update the requirement's **Status** and, if it is now built, the **Implementation** notes.
3. Record significant choices as a new [decision record](decisions/).
4. Add an entry to the [changelog](CHANGELOG.md).

Claude Code follows these steps automatically through the `product-docs` skill.
