---
name: product-docs
description: Maintain Filmera (formerly FilmXFund)'s product documentation in docs/product/. Use whenever the user describes a new feature, requirement, rule or product decision; when a feature is built, changed or removed in backend/ or frontend/; when asked what the product does or should do; and before designing or building a screen, to read the relevant spec.
---

# Maintaining Filmera product docs

`docs/product/` is the single source of truth for **what** Filmera (working name; formerly
FilmXFund) does and **why**. It must read
like it was written by an experienced product team: precise, structured, honest about what is and
isn't built. Start by reading `docs/product/README.md` (map, status vocabulary, ID scheme).

## When to update

| Trigger | Update |
| --- | --- |
| User describes a feature, rule or requirement | The feature spec (create one if the area is new), with new requirement IDs |
| A significant choice is made (architecture, scope, policy, trade-off) | New decision record in `decisions/` + its index |
| Code changes behaviour (built, changed, removed) | Requirement **Status** + the spec's **Implementation status** section |
| A question can't be answered yet | New row in `open-questions.md` |
| A question is answered | Mark it Resolved, move the outcome into the spec (and an ADR if significant) |
| Any of the above | One entry in `CHANGELOG.md` under today's date |

## Rules

1. **Verify before you write "Live".** Read the code (routes in `backend/cmd/api/main.go`, models,
   services, frontend routes) and confirm the behaviour works end to end. Partially built = In
   development. Describe gaps factually in **Implementation status**, with file references.
2. **Statuses:** only Live, In development, Planned, Proposed, Deprecated (defined in README).
   Things the team suggested but the user hasn't agreed are **Proposed** — never present your own
   suggestion as decided.
3. **Requirement IDs are permanent.** Format `<AREA>-<NNN>` (AUTH, PROF, CRE, VID, SOC, FEED, ADM, PLAT;
   ORG, PROP and INV are deprecated; add a new prefix to the README table when a new area starts). Never renumber or reuse; deprecate instead.
4. **One requirement = one testable statement.** "A code expires after 5 minutes", not "OTP should
   be secure". Put numbers in requirements; keep the reasoning in context/business rules.
5. **Decision records are immutable** once Accepted. To change a decision, write a new record that
   supersedes the old one and update the old record's status line.
6. **Use the glossary terms** (`glossary.md`). Add new terms there when they appear.
7. **Product truthfulness:** never write regulatory approvals, certifications, partnerships,
   celebrity participation or security guarantees Filmera doesn't have; never offer or imply
   financial returns (reward campaigns give non-financial rewards only).
8. **Keep docs about the product.** Implementation detail belongs in code comments/engineering
   docs; the spec only references files where it explains status or gaps.
9. **Update "Last reviewed"** on every document you touch, and the README document map when you
   add or rename a document.
10. **Ask, don't invent.** If a requirement is ambiguous, add an open question and ask the user,
    rather than filling the gap with assumptions stated as fact.

## Structure

```
docs/product/
├── README.md                 map, status vocabulary, ID scheme, how to change
├── overview.md               vision, users, principles, scope, success measures
├── glossary.md
├── filmera_product_blueprint.md  source vision and roadmap (reference)
├── system-overview.md        app, admin panel, API, separation rules, implementation status
├── data-model.md             entities and lifecycles
├── features/<area>.md        one spec per feature area (template: templates/feature-spec.md)
├── decisions/NNNN-<slug>.md  decision records (template: templates/decision-record.md)
├── open-questions.md
└── CHANGELOG.md
```

## Finishing

Tell the user, briefly: which documents changed, new requirement IDs, new open questions that need
their answer, and any mismatch you found between the docs and the code.
