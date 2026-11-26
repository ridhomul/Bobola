# Frontend: IBM Cloud (Carbon) restyle

The project owner chose IBM Cloud as the visual reference and chose the full
treatment: Carbon neutral gray, IBM Blue 60 as the accent, square components.

This supersedes the hrblock-inspired green direction recorded in
`tasks/frontend-redesign.md` for colour and component geometry. What survives
from that direction: the shell structure, the six screens, the role-aware
navigation, the football mark, and IBM Plex (which is already Carbon's own
typeface, so the type system needs no swap).

## Direction

- **Kind:** app screen (internal club operations console).
- **Reference:** IBM Carbon Design System / IBM Cloud. Studied from Carbon's
  published tokens, not from memory. Values below are copied from
  `@carbon/themes@11` and `@carbon/colors@11`.
- **Dial:** ENERGY 1 / RHYTHM 2 / MOTION 1.
- **Theme:** Carbon **White** theme. Ground `#ffffff`, page chrome `#f4f4f4`.
- **Accent:** IBM Blue 60 `#0f62fe`, hover Blue 70-ish `#0043ce` for the
  filled button, Blue 80 `#002d9c` for active.
- **Ink:** `#161616` primary, `#525252` secondary, `#6f6f6f` helper.
- **Borders:** `#e0e0e0` subtle, `#c6c6c6` strong, `#8d8d8d` control.
- **Support:** error `#da1e28`, success `#24a148`, warning `#f1c21b`,
  info `#0043ce`.
- **Focus:** `#0f62fe`, 2px, with a `#ffffff` inset so the ring shows on both
  light and dark surfaces.
- **Geometry:** square. `border-radius: 0` on every panel, control, tag and
  button. This is the single biggest visual change from the pill geometry.
- **Type:** IBM Plex Sans, Carbon's productive scale (12 / 14 / 16 / 20 / 28).
  IBM Plex Mono stays for record IDs and scores only.
- **No gradients, no shadows at rest, no glass.** Carbon separates surfaces by
  a tone step and a 1px border, which is what the app already avoids doing
  correctly.

## Carbon tokens mapped to the app's roles

| App role | Carbon token | White theme |
| --- | --- | --- |
| `--ground` | `background` | `#ffffff` |
| `--surface` | `layer-01` | `#f4f4f4` |
| `--raised` | `layer-hover-01` | `#e8e8e8` |
| `--active` | `layer-selected-01` | `#e0e0e0` |
| `--border` | `border-subtle-00` | `#e0e0e0` |
| `--rule` | `border-subtle-00` | `#e0e0e0` |
| `--control` | `border-strong-01` | `#8d8d8d` |
| `--text` | `text-primary` | `#161616` |
| `--muted` | `text-secondary` | `#525252` |
| `--faint` | `text-helper` | `#6f6f6f` |
| `--accent` | `blue-60` | `#0f62fe` |
| `--accent-strong` | `blue-70` | `#0043ce` |
| `--accent-soft` | `blue-10` | `#edf5ff` |
| `--focus` | `focus` | `#0f62fe` |
| `--positive` | `support-success` | `#24a148` |
| `--negative` | `support-error` | `#da1e28` |
| `--warning` | `support-warning` | `#f1c21b` |
| `--brand-deep` | `gray-100` | `#161616` |

## Work

- [ ] `styles.css`: replace the green token block with Carbon tokens; square
      every radius; retune buttons, inputs, tables, tags, pagination, tabs.
- [ ] `app.css`: Carbon UI shell. Dark (`#161616`) global header bar with the
      wordmark, and a `#f4f4f4` side panel; active row marked by a blue left
      border and white fill, per Carbon's UI shell.
- [ ] `sign-in-page.css`: the dark brand panel becomes Carbon gray 100, with
      blue used only for the one filled action.
- [ ] `home.css` and the five feature stylesheets: square panels, Carbon type
      steps, blue only for data and the single primary action.
- [ ] Keep every accessibility property: focus ring, 44px phone targets,
      cursor affordances, reduced motion.

## Done

- [x] `styles.css`: Carbon tokens, square radii, Carbon buttons (solid Blue 60
      primary, blue-hairline tertiary), Carbon focus outline, dark header bar.
- [x] `app.css`: UI shell — dark `#161616` brand/header, gray side panel with
      a hairline seam, current row marked by a blue left border and white fill.
- [x] `sign-in-page.css`: gray-100 brand panel, white mark, square
      notification for the error state.
- [x] `home.css`: the bright-green fixture tile became a neutral tile with a
      blue figure; `--accent-bright` removed as dead code.
- [x] `clerk.service.ts`: Clerk's own appearance follows the same tokens.
- [x] `index.html`: browser theme colour follows the dark header.
- [x] Contrast fix: Clerk's development-mode notice was Carbon warning yellow
      as text (1.5:1). Warning *text* is `#684e00`; the yellow is a fill only.

## Verification

- `npm run build`, `npm run lint`, `npm test`.
- `lint.mjs --app` on source.
- App-screen rules (`judgeApp`) on all six screens at 1440, 768, 390.
- Contrast recomputed on the new palette; Carbon's pairs are chosen to pass,
  the app's own combinations still have to be measured.
- Phone targets and overflow unchanged from the previous gate.

## Conflict to record

`tasks/frontend-redesign.md` documents the green direction. It is superseded
for colour and geometry by this document at the owner's request; the green
tokens must not be left anywhere as dead code.
