# Glossary

**Status:** Current · **Last reviewed:** 2026-10-23

Use these terms consistently in the UI, API, code and documentation. If two words could mean the
same thing, the one listed here wins.

| Term | Definition | In code / data |
| --- | --- | --- |
| **Portal** | One of the two separate FilmXFund products — the Investor portal or the Partner portal. Each has its own web app, users, login and session. | `user_type`: `investor` \| `partner` |
| **Investor** (investor user) | A person who uses the Investor portal to discover and invest in film proposals. | `investor_users` |
| **Partner** (partner user) | A person who uses the Partner portal to propose films. In the UI we may call them a *filmmaker*. | `partner_users` |
| **Organization** | The legal entity (production company, LLP, individual proprietor…) a partner proposes films on behalf of. One partner user owns one organization. | `organizations` |
| **Organization type** | The legal form of an organization: Individual, Private Limited, LLP, Partnership, Public Limited, Others. | `org_type` |
| **KYC** | *Know Your Customer* — FilmXFund's verification of who a user or organization is. A KYC record tracks the verification status. | `kyc` |
| **Verification type** | Whether a KYC record verifies an individual or an organization. | `INDIVIDUAL` \| `ORGANIZATION` |
| **Film proposal** | A film project a partner submits for funding: synopsis, team, budget, funding target, use of funds and documents. Called a *project* once it is approved. | Planned |
| **Review** | FilmXFund's assessment of an organization (KYC) or a proposal before it can progress. | — |
| **Fundraising** | The period in which an approved proposal accepts investments. | Planned |
| **Funding target** | The amount, in INR, a proposal aims to raise. | Planned |
| **Investment** | Money an investor commits to a fundraising proposal. | Planned |
| **OTP** | One-time password: a 6-digit code sent to the user's phone or email to log in or to verify a contact. | `otp:*` keys in Redis |
| **Contact** | A user's mobile number or email. Stored only once verified with an OTP; unique within a portal. | `phone_number`, `email` |
| **Primary identifier** | The contact a portal's login screen asks for first: email on the Partner portal, mobile number on the Investor portal. The other is always accepted. | — |
| **Account status** | Whether a user may log in (`active`, `suspended`, `deleted`). Set only by the system or operations; unrelated to KYC. | `status` |
| **Session** | A logged-in state for one portal, held in an HttpOnly cookie. A person can be logged in to both portals at once. | `inv_session_id`, `ptr_session_id` |
| **On-call API** | Internal endpoints used by FilmXFund staff to correct data, protected by a static token. | `/api/oncall/*` |
| **Projection** | A filmmaker's estimate of future figures. Always labelled as such; never shown as a result. | — |
