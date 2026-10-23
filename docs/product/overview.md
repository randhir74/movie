# Product overview

**Status:** Current · **Last reviewed:** 2026-10-23

## 1. Summary

FilmXFund is a film-financing marketplace. **Partners** — filmmakers and production companies —
propose film projects that need funding. **Investors** discover those proposals and invest in the
ones they believe in.

The product is delivered as **two separate portals**, each with its own web application, users and
login:

| Portal | Who uses it | What they do |
| --- | --- | --- |
| **Investor portal** | Investor users (`investor_users`) | Browse partners' film proposals, review details and risks, invest, and track their investments. |
| **Partner portal** | Partner users (`partner_users`) | Set up their organization, complete KYC, propose film ideas, and track review and fundraising. |

See [ADR 0001](decisions/0001-separate-investor-and-partner-portals.md) for why the portals are separate.

## 2. Problem

- **Filmmakers** struggle to reach individual backers beyond traditional studios and financiers,
  and lack a credible, structured way to present a project's budget and terms.
- **Individual investors** have no transparent way to discover film projects, understand what they
  are funding, and see the risks before committing money.

FilmXFund connects the two with a review process in the middle, so investors only ever see
proposals that have been checked, presented in a consistent, transparent format.

## 3. Users

| Persona | Portal | Goals | Key needs |
| --- | --- | --- | --- |
| **Investor** — an individual who wants to back films | Investor | Find projects worth funding; understand terms and risk; track money invested | Clear status of every project; documents; honest risk disclosure; simple, trustworthy checkout |
| **Partner** — a filmmaker or a representative of a production company | Partner | Raise funds for a film; present the project credibly; follow review and fundraising | Straightforward onboarding; clear verification requirements; feedback from review |
| **Operations** — FilmXFund staff (on-call, reviewers) | Internal | Verify organizations; review proposals; support users | Ability to correct data and move items through review |

## 4. Product principles

1. **Trust over flash.** Clarity and transparency come before visual effects.
2. **Status is always explicit.** A user can always tell whether a project is a draft, under
   review, approved, raising funds or funded — and whether an organization is verified.
3. **No promised returns.** We never imply guaranteed returns. Projections are labelled as
   projections and are never presented as results.
4. **Risks before commitment.** Terms and risk disclosures are shown, and acknowledged, before any
   investment is confirmed.
5. **No invented claims.** The product never states regulatory approvals, certifications,
   partnerships or security guarantees that FilmXFund does not actually have.
6. **Explain requirements where they apply.** Verification steps are explained at the moment the
   user needs them, with the reason and the next step.

## 5. Scope

### Current release (in progress)

| Area | Investor portal | Partner portal |
| --- | --- | --- |
| Login & signup (OTP) | Live | API: Live · UI: Planned |
| Organization creation | — | In development |
| KYC record (status `PENDING`) | Later (not in this release) | In development |

### Next

- Film proposals: create, save as draft, submit for review (partner portal).
- Proposal discovery and details (investor portal).

### Later

- Investor KYC (same model as partner KYC — see [ADR 0003](decisions/0003-partner-organization-kyc-first.md)).
- Investment checkout and payments.
- Portfolio, transaction history and project updates.
- Internal review tooling beyond the current on-call API.

### Out of scope (for now)

- Secondary trading of investments.
- Investors outside India; currencies other than INR.
- Mobile apps (both portals are responsive web).

## 6. Success measures (proposed)

Definitions are proposed; targets are to be set once there is baseline data.

| Measure | Definition |
| --- | --- |
| Partner activation | % of partner signups that submit organization details for KYC within 7 days |
| KYC throughput | Median time from KYC `SUBMITTED` to `VERIFIED` or `REJECTED` |
| Proposal review time | Median time from proposal submitted to first review decision |
| Investor activation | % of investor signups that view at least one proposal's details |

## 7. Related documents

- [System overview](system-overview.md) · [Data model](data-model.md) · [Glossary](glossary.md)
