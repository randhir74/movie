# Cinematic Editorial — design system reference

The source of truth is `frontend/shared/src/styles/tokens.css` (code) mirrored to the Stitch project
"Filmera — Milestone 1". Always read the file for exact current values; this is a map, not a replacement.
Each `--token` becomes a Tailwind utility (`--color-surface` → `bg-surface`/`text-surface`/`border-surface`).

## Colour tokens
**Surfaces (layer back-to-front):** `sunken #0b0c10` → `canvas #111318` → `surface #20232b` →
`elevated #292d37`. Use layering for depth; don't invent mid-greys.
**Text:** `fg #f3f0e8` (primary) · `fg-muted #a8adb8` (secondary) · `fg-subtle #7d828e` (tertiary/labels)
· `on-gold #111318` (text on gold).
**Borders:** `line #383d48` (default) · `line-strong #4c5260` (emphasis).
**Brand — gold, use sparingly:** `gold #c9a45c` · `gold-hover #d9b872` · `gold-pressed #b08d48`. Primary
actions, selection, key highlights only — never as a decorative fill or for body text.
**Status — meaning only, never decoration:** `positive #4e806c`/`positive-fg #7fb59d` ·
`danger #b95c56`/`danger-fg #e08a83` · `info #6f86a8`/`info-fg #9db2d1`.
**Tints (badge / selected backgrounds):** `tint-gold`, `tint-positive`, `tint-danger`, `tint-info`
(low-alpha versions of the above).

## Type
- `--font-serif` = Newsreader — editorial/display headings, hero moments.
- `--font-sans` = Inter — all UI, body, labels, controls.
- Pair a serif display with sans UI; don't set long body copy in serif.

## Radius & shape
- `--radius-sm 4px` (chips/tiny) · `--radius-md 8px` (controls: buttons, inputs) · `--radius-lg 12px`
  (cards, sheets). Full circle only for avatars.

## Layout widths & spacing
- `--container-page 1440` desktop frame (content 1312 + 64 margins) · `--container-reading 720` long text.
- Spacing uses Tailwind's default 4px scale (p-4 = 16px, gap-6 = 24px) — no custom spacing tokens.

## Component inventory (reuse, don't rebuild)
`shared/components/ui/`: `button`, `badge`, `checkbox`, `form-field`, `text-field`, `textarea-field`,
`phone-field`, `otp-input`, `notice`.
`shared/components/layout/`: `app-root`, `screen-top-bar`, `page-placeholder`, `error-state`,
`not-found-state`, `legal-page`, `current-year`.
`shared/components/brand/`: `logo`.
A new primitive goes in `shared/components/ui`, styled from tokens, so every portal inherits it.

## Rules of thumb
- One gold accent per view — if everything is gold, nothing is.
- Status colour must carry meaning (success/error/info), never brand flavour.
- Elevation via surface layer + border, not heavy shadows (dark UI).
- Changing a token means changing it in `tokens.css` **and** Stitch together — call it out when you do.
