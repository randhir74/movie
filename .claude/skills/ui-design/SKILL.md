---
name: ui-design
description: Design UI/UX for Filmera (screens, flows, mockups, visual design, layout, "design a page/screen", "how should this look", redesign). Stitch-first workflow — confirm requirements, generate/iterate screens in the Google Stitch project, review, then implement reusing the repo's design tokens and components. Enforces the "Cinematic Editorial" design system kept in sync between Stitch ("Filmera — Milestone 1") and frontend/shared/src/styles/tokens.css, and reuse of shared/components/ui + layout instead of inventing new styling. Companion to feature-design (approach) and clean-code (implementation). Use for any UI/visual/screen work; pair with frontend-design for visual-craft detail and the figma skills only when Figma is explicitly the target.
---

# UI/UX design — Filmera, Stitch-first

Design Filmera's UI the way the team already works: one coherent design system, screens shaped in
Stitch, then built from the repo's tokens and shared components. Do not invent a parallel look.

## The one design system — never drift from it

Filmera uses the **"Cinematic Editorial"** system. It lives in **two mirrored places that must stay in
sync**:
- **Stitch** project **"Filmera — Milestone 1"** (the visual source where screens are generated/iterated).
- **`frontend/shared/src/styles/tokens.css`** (the code source; each `--token` becomes a Tailwind
  utility — `--color-surface` → `bg-surface`, `--radius-lg` → `rounded-lg`).

**Rule:** read `tokens.css` before designing, and if a design needs a new token, change it in *both*
places and say so. Never hardcode a hex/px that a token already covers.

Its character (summarized from the tokens — always re-read for exact values):
- **Dark, cinematic surfaces** layered `sunken → canvas → surface → elevated`; warm off-white text
  (`fg` / `fg-muted` / `fg-subtle`).
- **Gold (`--color-gold`) is the only brand accent — use it sparingly**: primary actions, selection, key
  highlights. Not for decoration.
- **Status colors carry meaning only** (`positive`/`danger`/`info` + their `-fg` and `tint-*`), never
  decoration.
- **Type:** serif (Newsreader, `font-serif`) for editorial/display, sans (Inter, `font-sans`) for UI.
- **Radius:** controls `md` (8px), cards `lg` (12px), full circles only for avatars.
- **Layout:** desktop frame `--container-page` (1440), long-form text `--container-reading` (720).

## Reuse before you create

Before designing or building a screen, check what already exists and compose from it:
- **UI primitives:** `frontend/shared/src/components/ui/` — `button`, `badge`, `checkbox`, `form-field`,
  `text-field`, `textarea-field`, `phone-field`, `otp-input`, `notice`. Use these; don't restyle a new button.
- **Layout / states:** `frontend/shared/src/components/layout/` — `app-root`, `screen-top-bar`,
  `page-placeholder`, `error-state`, `not-found-state`, `legal-page`, `current-year`. Every screen's
  loading / empty / error / not-found states should reuse these, not ad-hoc markup.
- **Brand:** `components/brand/logo.tsx`.
If a genuinely new primitive is needed, add it to `shared/components/ui` so every portal gets it, and
style it from tokens.

## Workflow

### Step 1 — Requirements, and get them approved (gate before Stitch)
Clarify and restate what the screen/flow must do before touching Stitch:
- Which flow and step, the user and their goal, the states (loading/empty/error/success), the data shown,
  the primary action, responsive behavior, and any new component vs. reuse.
- Read the relevant `docs/product/` spec and, if one exists, the `feature-design` doc for this feature.
- **Present these requirements to the user and get explicit approval BEFORE any Stitch MCP call.** This is
  a hard gate (per the project's Stitch rule) — one approval per screen/batch, and re-confirm if
  requirements change. Do not call a Stitch tool on assumption.

### Step 2 — Shape it in Stitch
After approval:
- Orient first: `list_projects` / `list_design_systems` to find "Filmera — Milestone 1" and its design
  system; `list_screens` / `get_screen` to see existing screens so new work matches them.
- Generate or edit screens (`generate_screen_from_text`, `edit_screens`, `generate_variants`) using the
  Cinematic Editorial system and the approved requirements. Keep prompts specific: name the surfaces,
  the gold accent usage, the components, the states.
- If tokens/components changed in code, keep the Stitch design system aligned (and vice-versa).

### Step 3 — Review with the user
Show the Stitch screens (link / `download_file` previews). Walk the layout, states, and token usage.
Iterate in Stitch until approved. For extra visual-craft polish (type scale, spacing rhythm, hierarchy),
apply the **`frontend-design`** skill's guidance here — but within this system, not as a fresh look.

### Step 4 — Implement (hand off to clean-code)
Only after the design is approved, build it following the **`clean-code`** skill:
- Compose from `shared/components/ui` + `layout`; style strictly via token-backed Tailwind utilities.
- This is **Next.js 16 / React 19** — read `node_modules/next/dist/docs/` before routing/server-component work.
- Build every state (loading/empty/error) with the shared layout components.
- **Navigation & idempotency are design requirements, not afterthoughts:** back/forward and refresh must
  not break the screen or leave stale state; state that matters lives in the URL; double-submit guarded.
  (clean-code §5 enforces and tests this.)

## Where the other skills fit
- **`feature-design`** → defines the use case, data and API first; its doc tells you which screens/states exist.
- **`frontend-design`** → visual-craft detail *within* Cinematic Editorial (never a competing style).
- **`figma-*` skills** → only when the user explicitly wants work in the Figma file (design→code or
  code→Figma); the default UI workflow here is Stitch, not Figma.
- **`clean-code`** → the implementation bar once the design is approved.

## Checklist before calling a design done
- [ ] Requirements were approved before any Stitch call.
- [ ] Matches Cinematic Editorial; tokens used (no stray hex/px); Stitch and `tokens.css` in sync.
- [ ] Reuses `shared/components/ui` + `layout`; any new primitive added to `shared`.
- [ ] Loading / empty / error / not-found states designed, using shared layout components.
- [ ] Responsive; gold used sparingly; status colors only carry meaning.
- [ ] Back/forward + refresh safe; URL holds meaningful state; no double-submit.

---

# Added detail

## Design every state, not just the happy one
For each screen, design the full **state matrix** before calling it done. Reuse `shared/components/layout`:
| State | What to design | Component to reuse |
| --- | --- | --- |
| Loading | skeleton/spinner that matches final layout (no jump) | — / skeletons |
| Empty | why it's empty + the action to fill it | `page-placeholder` |
| Error | what failed + a retry | `error-state` |
| Not found / gone | graceful message (e.g. expired story) | `not-found-state` |
| Partial | some data, some still loading (e.g. processing video) | per-section |
| Success/content | the real UI | — |
A screen that only shows the content state is not finished.

## Accessibility (non-negotiable, part of the design)
- **Contrast:** body text meets WCAG AA (≥4.5:1) on its surface; large text ≥3:1. The dark palette is
  built for this — don't put `fg-subtle` on `elevated` for important text. Gold on dark is for accents,
  not long text.
- **Focus:** every interactive element has a visible focus ring; focus order follows reading order; never
  remove outlines without a replacement.
- **Keyboard:** everything operable without a mouse. The story viewer advances with arrow keys; dialogs
  trap focus and close on Esc; the carousel responds to left/right arrows (per the pages guide).
- **Semantics:** real `<button>`/`<a>`/headings/labels; `alt` on images; `aria-live` for async updates.
- **Reduced motion:** honour `prefers-reduced-motion` — story auto-advance and transitions degrade to
  instant/opacity. Never rely on motion alone to convey meaning.
- **Hit targets:** ≥44px on touch; full-screen story controls are thumb-reachable.

## Responsive
- Design mobile-first (Filmera is a social video app); then scale to the desktop frame
  (`--container-page` 1440, content 1312 + 64 margins). Long-form text caps at `--container-reading` (720).
- Stories are **vertical (9:16)**; the viewer letterboxes gracefully on wide screens, fills on mobile.
- Test the real breakpoints, not just two extremes; no horizontal scroll leaks; tap targets hold on small
  screens.

## Stitch prompt recipe (so generations stay on-system)
When prompting Stitch, always include: the **surface layering** (sunken/canvas/surface/elevated), **gold
used sparingly** for the one primary action, the specific **components** to use, the **state** being
shown, the **aspect ratio** (9:16 for stories), and the **typeface roles** (serif display, sans UI).
Generate the key state first, then variants for the other states. Keep screens consistent with existing
ones — pull an existing screen with `get_screen` and match it. Full token list in
`references/design-system.md`.

## Motion & microinteraction
- Motion is quick and purposeful (≈150–250ms, ease-out); it clarifies state change, never decorates.
- Loading never looks frozen; actions give immediate feedback (optimistic where safe, with rollback).

## Design review checklist (before implementation hand-off)
- [ ] Requirements approved before any Stitch call; screens match the approved `feature-design` doc.
- [ ] On-system: tokens only (no stray hex/px); Stitch and `tokens.css` in sync; gold sparing; status
      colours meaning-only.
- [ ] Reuses `shared/components/ui` + `layout`; any new primitive added to `shared` and tokenised.
- [ ] Full state matrix designed (loading/empty/error/not-found/partial/content).
- [ ] A11y: contrast AA, visible focus, keyboard-operable, reduced-motion, 44px targets.
- [ ] Responsive mobile→desktop; stories 9:16; no horizontal leak.
- [ ] Navigation safe: back/forward + refresh/deep-link restore or degrade gracefully; meaningful state in
      the URL; no double-submit. (clean-code §5 implements + tests this.)

## Express components in the same block notation (shared with feature-design)

Describe each non-trivial screen/component in the same line-by-line text blocks the `feature-design` plan
uses, so UI specs read consistently and map cleanly to the React components `clean-code` will build:

- **Structure block** — the component's props, state and handlers (`-` internal state, `+` props/public):
```
class StoryViewer:                 // shared/components/story/story-viewer.tsx
    - segmentIndex: int            // which segment is showing (also in URL)
    - isPaused: bool
    + stories: StoryGroup[]        // prop
    + onClose() -> void            // prop
    + advance() -> void            // next segment or next creator
    + recordView(storyId) -> void  // fire-and-forget, idempotent
```
- **Core logic block** — the key interaction, one step per line (e.g. what a tap/hold/advance does).
- **Edge-case block** — the states and hazards to handle, framed as "reject/handle before breaking":
```
Edge cases (handle before breaking):
    No active stories -> render empty state, hide tray
    Story expired/gone on open -> graceful "no longer available", not a crash
    Browser back/forward -> close/restore from segmentIndex in URL; cancel timers; no double view POST
    Double-tap share -> guard while mutation pending (no double open / double POST)
    prefers-reduced-motion -> no auto-advance animation
```
Lead the design of each screen with these blocks, then the visual (Stitch) and the state matrix fill them in.
