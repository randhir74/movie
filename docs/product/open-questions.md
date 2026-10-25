# Open questions

**Last reviewed:** 2026-10-23

Questions that block or shape a decision. When answered, record the answer here, move the outcome
into the relevant spec (and a decision record if significant), and mark the question **Resolved**.

| ID | Question | Why it matters | Affects | Owner | Status |
| --- | --- | --- | --- | --- | --- |
| OQ-001 | What exactly does partner signup collect, and is the organization created at signup or as a separate onboarding step right after? | Organization has many required fields (type, address, identifiers) that a new partner may not have at hand; asking for them at signup could hurt activation. | AUTH-010, ORG-001 | Product | **Resolved 2026-10-23:** signup collects only the verified contact; organization + PENDING KYC are created with the account; details are collected during KYC. See ADR 0004, AUTH-019, ORG-012. |
| OQ-002 | Which registration identifiers are required per organization type? | Today CIN, LLPIN and GSTIN are all mandatory and unique, but a company has a CIN *or* an LLPIN, and an individual has neither. A second organization with an empty identifier would fail. | ORG-003 | Product + Engineering | Open |
| OQ-003 | Which KYC status vocabulary do we keep? | Investor accounts use `not_started / in_progress / under_review / verified / rejected`; the KYC table uses `PENDING / SUBMITTED / REQUIRES_ACTION / VERIFIED / REJECTED`. Two vocabularies will confuse UI and reporting. | Data model, ORG-011 | Engineering | Open |
| OQ-004 | What documents are needed for organization KYC, per organization type? | Defines the KYC submission screen (ORG-008). | ORG-008 | Product + Compliance | Open |
| OQ-005 | What do the organization statuses (`DRAFT`, `PENDING`, `ACTIVE`, `INACTIVE`, `SUSPENDED`) mean, and how do they relate to KYC status? | Avoids two overlapping "is this organization OK?" signals. | Data model | Product | Open |
| OQ-006 | Are Approved proposals visible to investors before fundraising opens ("Opening soon")? | Builds anticipation vs. risk of showing projects that never open. | PROP lifecycle, INV-001 | Product | Open |
| OQ-007 | Who opens fundraising (partner or operations), and how long is the fundraising window? | Defines the Approved → Fundraising transition and the Closed state. | PROP-004 | Product | Open |
| OQ-008 | Is the public marketing site (landing page, public film browsing) part of the investor web app, the partner web app, or a third site? | Affects SEO, routing and which app owns shared public pages. | System overview | Product + Engineering | Open |
| OQ-009 | Should the partner portal reject or flag emails from free providers (gmail.com, yahoo.com…) since partners are verified by email domain? | Decides whether a personal email can stand in for an organization email. | AUTH-023, ORG-013, ADR 0005 | Product + Compliance | Open |
| OQ-010 | How is a whole KYC rejected outright (verification failed, not fixable by re-uploading), who may do it, and can it be reopened? Document decisions never produce KYC `REJECTED`. | Completes ORG-009 and defines the terminal state. | ORG-009, ORG-018, ADR 0006 | Product + Compliance | Open |
