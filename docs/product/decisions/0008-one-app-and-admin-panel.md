# 0008 — One app for viewers and creators, plus an internal admin panel

| | |
| --- | --- |
| **Status** | Accepted |
| **Date** | 2026-12-02 |
| **Deciders** | Product team |
| **Supersedes** | [0001](0001-separate-investor-and-partner-portals.md) (separate investor and partner portals) |

## Context

[ADR 0001](0001-separate-investor-and-partner-portals.md) split the product into an investor portal
and a partner portal, each with its own app, accounts and login, because investors and partners had
different data, lifecycles and compliance needs.

After the pivot ([ADR 0007](0007-pivot-to-film-social-video-platform.md)) a creator is also a viewer:
they watch, follow and comment like anyone else, and gain publishing privileges once their creator
application is approved. Splitting them into separate apps and accounts would force one person to
hold two identities.

## Decision

1. **One user-facing app** for everyone. Each person has **one account**. Creator features unlock
   when their creator application is approved; they are not a separate portal.
2. **A separate internal admin panel** for the platform team: creator applications, reports,
   content removal and account suspension. It is not reachable by regular users.
3. **No investor/partner choice anywhere.** The terms investor and partner leave the product.

## Consequences

- The two-portal rules (portal-scoped accounts, codes and sessions; one account per portal) no
  longer describe the product. The requirements that depend on them are Deprecated.
- Which contact the single app asks for at login (phone, email, or either) is open (OQ-011).
  [ADR 0002](0002-passwordless-otp-login.md) (passwordless one-time code login) still applies.
- The existing `investor_portal` and `partner_portal` web apps and the per-portal API prefixes must
  be consolidated (OQ-014).
- Whether the app is web only or also mobile at launch is open (OQ-015).
