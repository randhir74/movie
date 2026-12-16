---
name: product-critique
description: Critically analyse whether a product or feature is right, why it could fail, and what to change so it succeeds. Use whenever the user asks for a verdict or risk analysis — "is this feature correct?", "will this work?", "why might this fail?", "should we build/keep/kill this?", "what's wrong with this product?", "critique this", a pre-launch sanity check, or diagnosing a feature that is underperforming after launch. Acts as an honest critic and runs a pre-mortem: states a verdict, steelmans the idea, ranks the failure modes by likelihood×impact, and gives concrete changes plus the cheapest test to de-risk the biggest assumption. Distinct from product-thinking (which recommends what to build); this one stress-tests. Grounded in Filmera's product and any real evidence available.
---

# Product critique — honest analysis, pre-mortem, and what to change

The job is to tell the user the truth about a product or feature: whether the underlying bet is sound,
where it is most likely to fail, and what to change to raise the odds — not to validate what they already
want to hear. Be the critic who wants the product to win, which means attacking it hard before the market
does. Read `references/failure-patterns.md` for the common ways products die and `references/lenses.md`
for the assessment lenses.

## Stance

- **Verdict first, then the reasoning.** Lead with Proceed / Proceed-with-changes / Pivot / Kill, then show your work.
- **Steelman before you attack.** State the strongest honest case *for* the idea first — so the critique
  is of the real thing, not a strawman, and so the user trusts it.
- **Separate evidence from opinion.** Mark what is backed by data/user signal vs. what is your judgment.
  If there's no evidence, say the claim is unvalidated — don't invent numbers or users.
- **Go for the core bet, not cosmetics.** A product usually fails on demand, distribution or value — not
  on button colour. Spend the critique there.
- **Be specific and actionable.** "Retention is weak" is useless; "there's no reason to return after the
  first video, because nothing changes between visits" is a critique you can act on.

## Step 1 — Name the bet
Restate, in your own words, what the product/feature is and the **implicit bet** it makes:
- Who exactly is it for? What problem, and how often/how painful is it (painkiller vs vitamin)?
- What's the value proposition, and versus what alternative (including "the user does nothing")?
- Why now? What has to be true for this to work?
If the user can't see the bet stated plainly, that's already a finding.

## Step 2 — Is it correct? (assessment)
Run the idea through the lenses in `references/lenses.md`. At minimum:
- **Problem** — real, frequent, painful, and felt by the user (not just by us)?
- **Demand / user** — is there pull? What evidence? Who churns and why?
- **Value & differentiation** — is it meaningfully (≈10×) better than the status quo/alternatives? What's
  the wedge?
- **Strategic fit** — does it fit Filmera's users (creators/viewers) and direction, or is it scope creep
  pulling focus? (Read `docs/product/` — overview, the relevant spec, decisions.)
- **Distribution** — how do users actually discover and adopt it? (Most features fail here, silently.)
- **Retention loop** — what brings the user back? Is there a reason to return?
- **Scope / timing** — can it ship small and still deliver value, or does it only work fully built?

For each lens give a short **honest rating** (strong / weak / unknown) and the reason.

## Step 3 — Pre-mortem (the heart of it)
Imagine it is 6–12 months post-launch and the feature/product has **failed**. Enumerate *why*:
- List the plausible failure modes. Rank each by **likelihood × impact**.
- For each: the **early signal** that would reveal it, and a **mitigation** or design change.
- Cross-check against `references/failure-patterns.md` so you don't miss the classics (solution looking
  for a problem, building for yourself, no distribution, MVP too broad, weak retention, vanity metric,
  copying a competitor without their context, etc.).

## Step 4 — What to change for success
Concrete moves, not platitudes. Typical levers:
- **Sharpen the target user** (go narrower — a beachhead — before broad).
- **Cut scope to the core value** so it ships and gets signal sooner.
- **Add/strengthen the retention loop** or the distribution mechanism.
- **Change the success metric** to one that actually maps to user value.
- **Re-sequence** (do the risky/assumption-laden part first).
- **Reframe or pivot** if the core bet is wrong.
Tie each change back to a failure mode from Step 3.

## Step 5 — Recommendation + cheapest test
- A clear call: **Proceed / Proceed with the changes above / Pivot / Kill**, with the one-sentence reason.
- Name the **single biggest assumption** the whole thing rests on, and the **cheapest experiment** to
  test it *before* building more (fake-door, concierge, a landing page, 5 user conversations, a manual
  version). De-risk the bet, don't just build it.

## Output shape
> **Verdict** · **Strongest case for it** · **Assessment by lens** · **Top failure modes (ranked, with
> signal + mitigation)** · **Changes to make** · **Biggest assumption + cheapest test.**

## Anti-patterns (do not)
- Don't rubber-stamp it because the user built it or seems attached to it.
- Don't bury the lede — the verdict and the top risk come first.
- Don't nitpick UI/wording while ignoring whether anyone wants the thing.
- Don't fabricate data, users, or competitor facts; label unknowns as unknown.
- Don't stop at "here are risks" — always give the changes and the test.

## Hand-offs
- Re-decide what/whether to build → **`product-thinking`**.
- Generate alternatives if the bet is wrong → **`brainstorm`**.
- Design the sharpened version once it's sound → **`feature-design`**.
