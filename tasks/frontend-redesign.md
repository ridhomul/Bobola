# Frontend Redesign Checklist

Resumption of the paused frontend work. The build, lint, and test commands are
the ones the repository already runs; the design gate is the
`design-taste-frontend` inspector.

## Direction

- **Kind:** app screen (internal club operations console).
- **Style:** framed sheet — a tinted frame holding the sidebar and the top bar,
  with the work on a white sheet. Depth comes from one tone step, never a
  shadow.
- **Seed:** 1393946146.
- **Reference:** hrblock.com, studied in the browser rather than copied. What
  was taken: the dark-green ink (`#0b2a18`) instead of black, the deep green
  fill (`#005d1f`), one bright marker (`#00e95c`) used once per screen, fully
  rounded buttons, and the tighter headline tracking. What was not taken: its
  cream field, its eyebrow chips, its photography, and its marketing copy.
- **Brand:** Bobola, marked with a football drawn from one pentagon and its
  five seams. The mark lives in one component and takes its colour from the
  surface it sits on — deep green on the frame, bright green on the dark
  sign-in field.
- **Palette:** one ground, one ink, one accent. The accent is reserved for the
  one filled action and for data; chrome stays neutral. The bright marker is
  spent on the next-fixture date only.
- **Type:** IBM Plex Sans, with IBM Plex Mono for record IDs and scores only.
- **Idea:** the club's own record — squad, fixtures, performance, medical, and
  contracts as one sheet — becomes the framed workspace, with the sidebar
  showing exactly what the signed-in role may use.

## Shell

- [x] Role-aware sidebar replaces the placeholder header.
- [x] Brand mark is a football, drawn once in `shared/ui/brand-mark`.
- [x] One nav group filtered by the signed-in role's permissions.
- [x] Account block shows the account, its role, and sign-out.
- [x] Phone layout folds the sidebar into a drawer behind a menu button.
- [x] Skip link, landmarks, and visible focus on every control.
- [x] Custom outline icon set in the shell and page controls.

## Foundation

- [x] Colour roles as CSS custom properties: one ground, one ink, one accent.
- [x] IBM Plex Sans and Mono self-hosted with the SIL Open Font License.
- [x] Flat surfaces separated by a tone step; no shadow on anything at rest.
- [x] Type floor of 13px for labels and data, 12px for the quietest sublines.
- [x] Per-feature CSS folded into the shared foundation.

## Screens

- [x] Sign-in: product statement, the club's five areas, and the Clerk widget.
- [x] Overview: next fixture, recent results with form, squad summary, club areas.
- [x] Squad: filter bar, player table, and archive control.
- [x] Matches: filter bar, match table, and detail view.
- [x] Performance: filter bar, statistics table, and detail view.
- [x] Medical: filter bar, injury history, and detail view.
- [x] Contracts: filter bar, contract history, and detail view.
- [x] Shared empty, error, loading, and badge states on the same foundation.
- [x] Loading, empty, success, and authorization states handled on every screen.

## Brand

- [x] Product named Bobola in the shell, the sign-in page, the browser title,
      the route titles, and the footer.
- [x] Football mark component, coloured per surface.
- [x] Reference palette applied: green-black ink, deep green fill, one bright
      marker, fully rounded buttons.
- [x] The next-fixture date is the screen's single bright marker.

## Bugs found and fixed

- [x] **Sign-in broken on port 8091.** Clerk signs in as the browser origin, so
      moving the canonical frontend changed the authorized party and every
      token was rejected with `authorized party is not allowed`.
- [x] **Sideways scroll at 390px.** An absolutely positioned `.visually-hidden`
      span escaped the static `.table-wrap`, widening the document by 94–201px
      on Players, Matches, and Performance.
- [x] **Clerk buttons carried a drop shadow.** Clerk injects its own
      stylesheet at runtime and replaces the mount node, so the override could
      not live in the sign-in component stylesheet. It now lives in the global
      sheet, scoped to the sign-in card, with enough specificity to win
      whatever order the sheets load in.
- [x] **The sidebar showed a raw email address.** It now shows the local part.
- [x] **The sign-in note overflowed the phone edge.** Constrained to the card
      width and stacked under the form on a phone.
- [x] **Clerk's dev-mode notice failed contrast.** It now uses the warning ink
      instead of the vendor orange.
- [x] **Identity columns showed truncated UUIDs.** Performance, Medical, and
      Contracts reference a player by ID only. `PlayerNameService` loads the
      squad once and resolves the name, with the identifier kept beneath it.
- [x] **Nearly half the overview's text sat under 13px.** Data-bearing text
      moved to the 13px step; only badges, avatars, and the footer keep 12px.

## Verification

- [x] `npm run lint` — clean.
- [x] `npm run test` — 20 files, 60 tests, all passing.
- [x] `npm run build` — clean.
- [x] `lint.mjs` on the source — 0 FAIL, 0 WARN.
- [x] `inspect.mjs` on the sign-in page — 0 FAIL at 1440, 768, and 390.
- [x] The six app screens measured with the inspector's own probe and judge
      rules inside an authenticated session — 0 FAIL and 0 WARN across
      6 screens x 3 widths.
- [x] Browser-verified on 8091 as the synthetic Scout account: navigation,
      data loading, and the correct access-denied handling on Contracts and
      Medical.
- [x] Browser-verified on 8091 as the synthetic Director account, which is
      denied neither module: all six destinations are offered, and the six
      screens measure with 0 FAIL at 1440 and 390.
- [x] Player names resolve in the Performance, Medical, and Contracts lists,
      with the record identifier kept beneath the name.
- [x] Travis PR build green.

## Related pull request

PR #28 (`fix/nginx-libxslt-cve`) fixes three HIGH CVEs in `libxslt` that
arrived inside the pinned `nginx:1.30.6-alpine` base image and failed the
Trivy gate. The fix is merged into this branch as well, so either pull request
can land first.

## Notes

- The inspector opens a signed-out browser profile, so it can only reach the
  sign-in page. The app screens were measured by running the inspector's own
  `probe` and `judgeApp` functions inside an authenticated browser session.
  `.taste-skill/measure-apps.mjs` builds the bundle for this.
- Only synthetic data was used. The Scout role is denied the Medical and
  Contract modules, so no medical or contract record contents were read.
- The sign-in page keeps one warning: the brand panel holds a deliberate band
  of empty space under the area list. It is the page's single rest, and the
  panel carries the product's statement, its five areas, and the platform
  line above it.
