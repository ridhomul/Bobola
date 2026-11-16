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
- **Palette:** one ground, one ink, one accent. The accent is reserved for data
  and one control; chrome stays neutral.
- **Type:** IBM Plex Sans, with IBM Plex Mono for record IDs and scores only.
- **Idea:** the club's own record — squad, fixtures, performance, medical, and
  contracts as one sheet — becomes the framed workspace, with the sidebar
  showing exactly what the signed-in role may use.

## Shell

- [x] Role-aware sidebar replaces the placeholder header.
- [x] Brand mark drawn for this product, not a letter in a box.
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

## Bugs found and fixed

- [x] **Sign-in broken on port 8091.** Clerk signs in as the browser origin, so
      moving the canonical frontend changed the authorized party and every
      token was rejected with `authorized party is not allowed`.
- [x] **Sideways scroll at 390px.** An absolutely positioned `.visually-hidden`
      span escaped the static `.table-wrap`, widening the document by 94–201px
      on Players, Matches, and Performance.
- [x] **Clerk buttons carried a drop shadow.** Flattened through the
      appearance API and a scoped rule on the sign-in card.
- [x] **The sidebar showed a raw email address.** It now shows the local part.
- [x] **The sign-in note overflowed the phone edge.** Constrained to the card
      width and stacked under the form on a phone.

## Verification

- [x] `npm run lint` — clean.
- [x] `npm run test` — 19 files, 57 tests, all passing.
- [x] `npm run build` — clean.
- [x] `inspect.mjs` on the sign-in page — 0 FAIL at 1440, 768, and 390.
- [x] The six app screens measured with the inspector's own probe and judge
      rules inside an authenticated session — 0 FAIL across 6 screens x 3
      widths.
- [x] Browser-verified on 8091 as the synthetic Scout account: navigation,
      data loading, and the correct access-denied handling on Contracts and
      Medical.
- [x] Browser-verified on 8091 as the synthetic Director account, which is
      denied neither module: all six destinations are offered, and the six
      screens measure with 0 FAIL at 1440 and 390.
- [ ] Travis PR build green.

## Notes

- The inspector opens a signed-out browser profile, so it can only reach the
  sign-in page. The app screens were measured by running the inspector's own
  `probe` and `judge` functions inside an authenticated browser session.
  `.taste-skill/measure.mjs` does this.
- Only synthetic data was used. The Scout role is denied the Medical and
  Contract modules, so no medical or contract record contents were read.
- The two remaining warnings are deliberate: the app-screen rules exempt
  picture floors, focus points, and hero voids from app screens, and both
  screens in question show an access-denied state below their filter bar.
