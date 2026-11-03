# Football Club OS frontend

Angular 22 workspace for the internal Football Club OS interface. The
application currently contains the Milestone 1 shell: header, primary
navigation, skip link, main landmark, home route, wildcard not-found
route, and footer.

No domain data, API calls, authentication, or authorization are
implemented in this milestone.

## Local commands

```bash
npm ci
npm run lint
npm run test -- --watch=false
npm run build
npm start
```

`npm start` serves the application on `http://localhost:4200/`. The
production build is written to `dist/frontend`.

Node 24.21.0 is pinned in the repository `.nvmrc`. The full toolchain,
Docker Compose baseline, and security rules are documented in
[the development guide](../docs/development.md) and
[AGENTS.md](../AGENTS.md).
