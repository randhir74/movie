# Investor discovery & investment

| | |
| --- | --- |
| **Status** | Deprecated |
| **Portal** | Investor |
| **Last reviewed** | 2026-12-02 |
| **Related** | [Film proposals](film-proposals.md) · [Data model](../data-model.md) |

> **Deprecated 2026-12-02.** Filmera no longer has investors or investments
> ([ADR 0007](../decisions/0007-pivot-to-film-social-video-platform.md)). This spec is kept for
> history; its requirement IDs are never reused.

## 1. Overview

Investors browse film proposals that have passed review, read everything needed to decide —
synopsis, team, budget, use of funds, terms, risks and documents — and invest in proposals that are
fundraising. They then follow their investments in a portfolio.

## 2. User stories

- As an **investor**, I want to browse and filter films by genre, language and fundraising status.
- As an **investor**, I want a proposal page that shows the terms, risks and documents before I
  commit any money.
- As an **investor**, I want a clear review screen with the amount, fees and terms before I confirm.
- As an **investor**, I want to see all my investments and transactions in one place.

## 3. Requirements

### Discovery

| ID | Requirement | Status |
| --- | --- | --- |
| INV-001 | Investors see only proposals that are Fundraising, Funded or Closed (and Approved, if [OQ-006](../open-questions.md) is accepted). Drafts and proposals in review are never visible. | Deprecated |
| INV-002 | Browse as a poster grid with search and filters (genre, language, status). Each card shows status, amount raised, funding target and % funded. | Deprecated |
| INV-003 | The proposal page shows synopsis, team, budget, use of funds, terms, risks, documents and the organization's verification status. | Deprecated |
| INV-004 | Funding progress shows the exact amount raised and target; the percentage is rounded down so a raise never appears complete early. | Deprecated |
| INV-005 | Investors can save proposals to a watchlist. | Deprecated |

### Investment

| ID | Requirement | Status |
| --- | --- | --- |
| INV-010 | Investing requires the investor's KYC to be verified (investor KYC is a later release). Until then, the invest action explains what is needed. | Deprecated |
| INV-011 | Before confirming, the investor sees the amount, fees, total payable and terms, and must acknowledge the risk disclosure. | Deprecated |
| INV-012 | The investor sees clear payment states: processing, successful, failed (with no money deducted, or how it will be refunded). | Deprecated |
| INV-013 | Minimum and maximum investment amounts per proposal are defined by the proposal's terms. | Deprecated |

### Portfolio

| ID | Requirement | Status |
| --- | --- | --- |
| INV-020 | A portfolio lists every investment with the proposal's current status and amount invested. | Deprecated |
| INV-021 | Transaction history lists every payment and refund. | Deprecated |
| INV-022 | Investors receive the project updates and documents partners publish for funded proposals. | Deprecated |
| INV-023 | Figures are labelled as actual or projected; projections are never shown as returns. | Deprecated |
