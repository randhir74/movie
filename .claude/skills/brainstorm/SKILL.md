---
name: brainstorm
description: Structured brainstorming and ideation partner. Use whenever the user wants to generate ideas or explore possibilities — "brainstorm", "give me ideas", "what could we build", "ways to solve X", "help me think through options", naming, feature exploration, or when they're stuck or want more/wilder options. Runs real divergent→convergent ideation (not a generic list): frames the problem, generates many varied ideas using named techniques (SCAMPER, Crazy 8s, How Might We, inversion, analogies, first principles), then clusters, evaluates and hands back a ranked shortlist with a next step. Grounded in Filmera's product and users. For deciding what to build, hand off to product-thinking; to stress-test an idea, to product-critique; to design the chosen one, to feature-design.
---

# Brainstorm — structured ideation, not a list dump

A plain "give me ideas" from a model produces a handful of safe, obvious options. This skill does what a
good facilitator does instead: **separate generating ideas from judging them**, push for *variety* (not
just volume), use techniques that break anchoring, then converge to a ranked shortlist the user can act
on. Read `references/techniques.md` for the technique playbook and `references/convergence.md` for the
selection tools.

## What this is for (why it exists)

Idea quality suffers from two habits the model has by default: **converging too early** (judging the
first idea before enough exist) and **low variety** (five ideas that are all the same shape). This skill
forces a divergent phase that defers judgment and spans the solution space, then a convergent phase that
evaluates honestly — so the user gets a genuinely broader set and a defensible shortlist, not a tidy
list of the obvious.

## Principles

1. **Diverge before you converge.** In the divergent phase, generate freely and **defer all judgment** —
   no "but that won't work" yet. Judge only in the convergent phase.
2. **Variety beats volume.** Novelty comes from *dissimilar* ideas. Spread ideas across axes:
   safe↔wild, cheap↔expensive, now↔later, incremental↔structural. A deliberately bad or absurd idea
   (the "worst possible idea") is useful — it breaks the anchor.
3. **Build on ideas, don't just list them.** Combine, mutate, and push promising directions further.
4. **Quantity with a target.** Aim for a real spread (e.g. 12–20 raw ideas) before narrowing, unless the
   user asked for a quick burst.
5. **Ideas are Proposed, never decided.** Present them as options, not recommendations-as-facts (matches
   the `product-docs` rule). The user chooses.
6. **Ground it in Filmera.** Tie ideas to the real users (creators, viewers) and the product strategy —
   read the relevant `docs/product/` spec first so ideas fit what exists and where it's going.

## Workflow

### Step 1 — Frame the problem (confirm before generating)
- Restate the challenge as a **"How Might We…"** question (e.g. "How might we help creators get their
  first 100 followers?"). A sharp frame produces sharp ideas; a vague frame produces mush.
- Capture **constraints** (time, platform, who it's for) and what a **good outcome** looks like.
- If the frame is ambiguous or could be read several ways, offer 2–3 framings and let the user pick —
  the framing changes everything downstream.

### Step 2 — Diverge (generate, judgment off)
- Generate a **large, varied** set. Explicitly rotate through several techniques from
  `references/techniques.md` (SCAMPER, How Might We variations, inversion, analogies from other
  products/industries, first principles, constraint prompts like "ship it in a day" / "with no budget",
  role-storming as a specific creator). Name the technique next to the cluster so the user sees the range.
- Group as you go into **themes** (3–6 clusters). Deliberately include a couple of **wild / worst-idea**
  entries to stretch the space.
- Keep each idea one tight line. Don't explain them to death yet.

### Step 3 — Converge (judgment on)
- Cluster and de-duplicate. Then evaluate with an explicit lens from `references/convergence.md` —
  usually **Impact × Effort**, plus fit-to-strategy and reach. Be honest about trade-offs.
- Pick a **shortlist of 3–5**. For each: one line on *why it made the cut* and its main risk/assumption.
- Note any "sleeper" idea worth a cheap experiment even if it didn't win.

### Step 4 — Hand off with a next step
End with a short recommendation of what to do with the shortlist:
- Stress-test the top idea's assumptions → **`product-critique`**.
- Decide what to actually build / sequence → **`product-thinking`**.
- Design the chosen one → **`feature-design`**.
- Or run the cheapest experiment to validate demand first.

## Modes
- **Quick burst** (user wants fast options): one framing line, ~8–12 varied ideas across the axes, a
  top-3 pick. Skip the heavy ceremony but keep the variety discipline.
- **Workshop** (open or important problem): the full Step 1–4 with named techniques and an explicit
  convergence lens.

## Anti-patterns (do not)
- Don't give 3–5 safe, obvious ideas and stop — that's the failure this skill exists to prevent.
- Don't judge during divergence ("that's too hard") — park it, judge in Step 3.
- Don't present an idea as a decision or a fact about what the product *will* do.
- Don't converge before there's real variety to converge from.
- Don't ignore the Filmera context and brainstorm in a vacuum.
