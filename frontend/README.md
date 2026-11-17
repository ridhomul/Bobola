# Bobola frontend

Angular 22 workspace for Bobola, the internal club-management interface:
players, matches, performance, medical, and contracts.

The application is a role-aware shell. Clerk handles sign-in, every API call
carries a bearer token, and the sidebar shows only the areas the signed-in
role may use. Backend authorization remains authoritative; the client never
decides access on its own.

## Local commands

```bash
npm ci
npm run start
npm run lint
npm run test
npm run build
```

The design foundation lives in `src/styles.css`; the direction and the
verification record are in `../tasks/frontend-redesign.md`.
