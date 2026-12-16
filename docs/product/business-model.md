# Business model and the participation ladder

| | |
| --- | --- |
| **Status** | Proposed — direction agreed in discussion, not yet built; monetization and some verification details are open |
| **Owner** | Product |
| **Last reviewed** | 2026-12-11 |
| **Related** | [Overview](overview.md) · [Data model](data-model.md) · [Creator onboarding](features/creator-onboarding.md) · [Talent discovery](features/talent-discovery.md) · [Glossary](glossary.md) · blueprint |

This document answers two questions the feature specs assume but never state: **which business Filmera is
building**, and **who may do what on it** (the Author → Creator → Verified Pro ladder and how someone is
verified). It supersedes the earlier assumption that only an approved creator may post (see §3 and §8);
that change needs a decision record before it is built.

> Names like a well-known actor or director are used below only as **illustrative examples** of a category
> of user. They are not claims that any such person is on Filmera.

## 1. The strategic bet

There are two businesses one could build here:

- **A — Consumer entertainment app** ("TikTok for film fans"): open to all, "creator" is an engagement
  status, monetised via the creator economy / ads at scale. Fast growth, weak moat, fought against giants.
- **B — Professional network + marketplace** ("where film talent is discovered and hired"): a credible
  professional layer is central, monetised via the hiring/opportunities marketplace. Slower, but a real
  moat and real revenue.

**Direction: B, with an open consumer front-end as the funnel.** Open posting + feed is how people arrive
and stay; the verified-professional + opportunities layer is why Filmera is defensible and how it earns.
We do not try to out-TikTok TikTok; we win the film/entertainment niche no one else serves well, and we
**keep that niche** — becoming "everyone's creator app" would forfeit the only advantage we have.

## 2. Moat and monetisation

- **Moat:** the **professional graph** — a place where film/entertainment talent is discoverable and
  hireable. That is what Instagram/TikTok are not built for, and it is a two-sided network effect
  (talent on one side, people hiring talent on the other).
- **Monetisation candidates** (later; all **Proposed**, ordered by credibility):
  1. **Opportunities / hiring marketplace** — casting directors, production houses pay to post roles or
     reach verified talent. Strongest and most defensible.
  2. **Pro subscriptions** — pros pay for analytics, discovery boost, opportunity tools.
  3. **Creator monetisation** — tips / subscriptions with a platform take.
  4. **Ads** — only at real scale; ignore for now.
- **Implication that governs everything below:** the asset we monetise is the **Verified Pro** tier. So it
  must stay credible — it must never collapse into "anyone popular", or we weaken the thing we can charge
  for.

## 3. Participation ladder — Author → Creator → Verified Pro

Posting is **opened to everyone** (this replaces creator-gated posting; see §8). Status becomes a ladder,
not a gate:

| Rung | Who | Can do | How you get it |
| --- | --- | --- | --- |
| **Author** | Every signed-in user | Post photos/videos/stories, comment, follow, be followed, have a profile | Just sign up |
| **Creator** (earned) | Authors who build a real audience here | Creator badge + creator tools (analytics, later monetisation) | **Earned** on transparent, published thresholds (consistent posting + an audience/engagement bar). No automatic content-quality classification in v1. |
| **Verified Pro** (credentialed) | Confirmed film/entertainment professionals | The above + the opportunities/hiring layer and pro tools | **Granted** on validated identity + professional credentials (see §6). Not earned by going viral. |

Why open posting: gating posts behind a manual creator application starves supply at the most fragile
stage (cold-start), adds heavy onboarding friction, and does not scale (manual review is subjective — it
is exactly why "is a cricketer or a singer a creator?" has no clean answer). Opening posting removes all
three problems; the professional signal is protected by the **Verified Pro** rung instead.

## 4. Two independent axes (the 2×2)

"Creator" and "Verified Pro" are **not one line** — they answer different questions, so they are separate
axes and a user can move on both, in any order.

- **Axis 1 — on-platform audience (earned):** has this person built an audience *here*? Behavioural, grows
  over time. → **Creator**.
- **Axis 2 — external credibility (verified):** is this person a real, credible professional in the real
  world? Identity + credentials that exist *before* any post. → **Verified Pro**.

| | Low on-platform audience | High on-platform audience |
| --- | --- | --- |
| **Low external credibility** | Author (normal user) | **Creator** — a homegrown Filmera star |
| **High external credibility** | **Verified Pro** — famous newcomer, verified at onboarding | **Verified Pro + Creator** — the ideal |

Movement between cells is free and expected:
- A famous director (e.g. a veteran filmmaker) is **maxed on axis 2, zero on axis 1 on day one** → granted
  Verified Pro at onboarding regardless of audience; picks up Creator automatically once they post.
- An unknown who blows up here → **Creator**; if they then show professional credentials (or their
  on-platform track record itself becomes the credential) → they **also** become Verified Pro.
  **Earned → Verified is a real path**; the two systems feed each other.

## 5. Exposure and ranking

Rank content by **quality + engagement + relevance to the viewer**, with a **guaranteed cold-start window**
so every new post gets sampled fairly. A Creator/Pro badge is a **trust signal** (and at most a modest
ranking input) — it must **not** hard-bury normal users. A blunt "creator content weighted up" rule creates
rich-get-richer dynamics that demotivate new authors and kill the very supply open posting unlocks.

## 6. Verification — how Verified Pro is granted

**Principle: verify identity + professional credibility, not popularity.**

### Signals
| Signal | What it proves | Use |
| --- | --- | --- |
| **OAuth link to an external account** (Instagram/YouTube/…) | **Ownership** — they control that account | Required building block; good, low-friction |
| **The linked account is itself official/verified** (platform check, official channel) + name matches | Strong **identity** evidence | Strong input to the Identity checkmark |
| **Film credentials** (IMDb/credits, portfolio, agency/management confirmation, notable body of work) | **Professional** credibility | Required for the **Pro** tier |
| **Follower / subscriber count** | Reach/influence only | **Weak triage only — never the gate** |

Why follower count is not the decider: it measures *influence*, not *credibility*. The most valuable film
pros are often behind the camera (directors, cinematographers, casting directors, editors) with small or
zero social followings, while an influencer or cricketer with millions is not a film professional. Gating
on followers would reject the right people and admit the wrong ones — inverting the moat. (It is also
technically awkward: these APIs restrict follower-count and verified-status reads.)

### External blue checks (Instagram/Facebook/…) — do they auto-grant Verified Pro? **No.**
Since Meta Verified (2023), an external blue check is largely a **paid subscription** behind a
government-ID check. It confirms **identity**, not notability or profession. So:
- External verified account → **strong evidence for the Identity checkmark** (especially with OAuth
  ownership + name match). Inherit it for *that*.
- It says **nothing about Pro status** → the film-credential check still applies.
- Treat it as a **fast-track accelerator, not an automatic pass**: external-verified **+** OAuth-owned **+**
  film credentials → near-automatic Verified Pro; external-verified **without** credentials → identity
  checkmark at most, not Pro. Do not outsource the brand's trust tier to Meta's paid program.

### Two process tiers
- **White-glove, proactive — notable figures.** We (founder/BD) reach out, confirm through
  management/agency/official channels, and **grant Verified Pro at onboarding**. This is a growth activity,
  not a review queue; the set of genuinely notable film people is small, so manual is a feature here, not a
  bottleneck. **Never gate a real-world professional behind on-platform virality.**
- **Self-serve, evidence-based — the long tail of working pros.** Submit evidence (credits, IMDb,
  portfolio, agency letter, ID) → reviewed → Verified Pro. A simple form-plus-review is fine to start; it
  hardens into a pipeline as we scale.

### Anti-impersonation (the real risk)
The failure mode is verifying the **wrong account**, not verifying too slowly. **One verified account per
real person**, confirmed through official/management channels for notable people, with fast takedown of
impostors. Owning an external account that is itself official + OAuth-proven is the core anti-impersonation
signal.

### 6.1 Verification playbook (how a reviewer actually confirms a Verified Pro)

Two traps to avoid: **(a)** a plain AI "confirming" claims from its own memory — it hallucinates and is gameable; **(b)** verifying the *claim* without verifying the *claimant* — an impostor wearing a real professional's credentials. A photo does **not** solve either: appearance proves what someone looks like, not what they have done.

**What the applicant submits — referenced claims, not free text.**
- For each piece of work: the **named title**, their **role**, and a **verifiable reference/link** (IMDb/IMDbPro, the OTT/YouTube credit, a guild ID, an agency page). "I worked on films" without references is not accepted on its own.
- The external account(s) to link (for the claimant-link, below). Optional: showreel/portfolio, press, awards.

**The three checks (they must line up):**
1. **Professional check — is the work real?** An AI assistant **with source access** (search/retrieval tools, *not* its own memory) cross-checks each referenced claim against the actual source and returns **evidence** — found/not found, match confidence, the link, red flags. The AI is a **researcher and triage layer, never the final judge.**
2. **Claimant link — did *this* applicant earn it?** Tie the applicant to the credited identity **without heavy KYC**: they **OAuth-own an account publicly associated with that professional** (e.g. the IMDb/agency page lists their official social; they prove control via OAuth). This closes the impostor gap. Where there is no public footprint, a reference/vouch or manual judgment is required.
3. **(Optional) anti-impersonation for notable people:** a liveness selfie matched to known public photos — **identity only, never the professional decision.**

**The decision:**
- A **human grants Verified Pro** on the AI's evidence, reviewing the strongest credential **at its source** — early on, and always for high-value or ambiguous cases.
- Later, **auto-approve only clean, high-confidence, source-verified passes**; route the rest to review.
- Follower count = triage priority only, never the gate. Photo/liveness = identity only. A plain LLM = never the final arbiter.

**Reviewer checklist:**
- [ ] Each claimed credit verified **at its source** (not a screenshot/PDF).
- [ ] Applicant **linked to the credited identity** (owned, publicly-associated account) — not merely that the credit is real.
- [ ] External blue check (if any) treated as **identity evidence, not a Pro grant**.
- [ ] At least one **strong** credential; weak/forgeable evidence → request more.
- [ ] **One Verified Pro per real person**; badge is **revocable** if misrepresented.

**Biometrics/compliance:** if a liveness/photo step is used, face data is sensitive/biometric under DPDP (India), GDPR and BIPA — explicit consent, minimal retention, and prefer a KYC/liveness **vendor** (HyperVerge, IDfy, Signzy, Onfido, Persona, AWS Rekognition, FaceTec) over storing raw biometrics yourself.

## 7. The three statuses (keep them distinct)

| Status | Means | Granted by |
| --- | --- | --- |
| **Verified (identity checkmark)** | "This account is really who it claims" | Validated evidence (external official account + OAuth, or ID) — at onboarding |
| **Pro** | "Confirmed film/entertainment professional" → unlocks opportunities/hiring/pro tools | Film-credential check (comes with verification for notable pros; working pros prove credits) |
| **Creator** | On-platform audience/engagement | Earned automatically on thresholds; independent of the other two |

A veteran director = Verified + Pro at onboarding (granted), Creator follows (earned). We grant the first
two; we never wait on the third.

## 8. What this changes in the product

- **Deprecates "an approved creator application is required to post."** Posting opens to all Authors. The
  former creator-application/review flow (`creators` SUBMITTED → APPROVED, etc. in the
  [data model](data-model.md)) is **repurposed as the Verified Pro process**, not a gate on posting.
- **Data-model impact (Proposed):** a user carries three independent signals — `isVerified` (identity),
  `proStatus` (professional tier), `creatorStatus` (earned). To be specified when this is accepted.
- **Specs to revise when accepted:** [Glossary](glossary.md) ("Creator"/"Professional"),
  [Creator onboarding](features/creator-onboarding.md), [Data model](data-model.md),
  [Talent discovery](features/talent-discovery.md), and a **new decision record** recording the bet (§1)
  and the ladder (§3).
- **A fourth role — Hirer — and two surfaces.** The hiring side is a **separate verified account type**
  (casting directors, producers, directors, production houses), not a rung of the talent ladder. The product
  is **one graph with two doors:** talent/consumers live in the **Filmera app**; hirers work in a gated
  **Filmera Pro web** tool (and a hidden in-app section). This keeps recruiter UI out of the consumer feed
  **without** splitting talent into a second app (which would break the flywheel and rebuild a dead résumé
  database). Detail in [Casting and hiring](features/casting-and-hiring.md).
- **Trust & safety is a moat, not an afterthought.** Private audition videos + unverified "producers" is a
  predator/scam risk; mandatory **hirer verification**, talent consent/control and minor protection are
  core. A *safe, verified* casting space is itself a differentiator.
- **The wedge vs. funded competitors** (Talentrack, LetsFAME, Castkro, Kinosphere, Movie Audition): the
  content app is the talent funnel, so Filmera's casting supply is **cheaper to acquire, richer to evaluate
  and stickier** than a standalone casting database. Funding there proves the market is real; the wedge is
  why Filmera wins. See [Competitor teardown](competitor-teardown.md).

## 9. Open questions
Tracked in [open-questions.md](open-questions.md): OQ-027 (earned-Creator thresholds), OQ-028 (does external
identity-verification auto-grant the plain checkmark), OQ-029 (first monetisation wedge + timing),
OQ-030 (verification evidence standards for non-social pros).

## 10. Next step
Lock the strategic bet (§1) and the ladder (§3), write the decision record, then revise the specs in §8.
Cheapest validation before committing to the marketplace revenue (B): talk to 5–10 real film people
(a casting director, an indie director, an aspiring actor) — would they use Filmera to find / be found for
work, and would anyone pay for it?
