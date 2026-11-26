# Release records

One entry per production release. The release process
([release-process.md](release-process.md)) requires the deployed SHA and the
result to be recorded; this file is that record.

| Tag | Commit | Date | Contents | Staging | Production promote |
| --- | --- | --- | --- | --- | --- |
| v0.5.3 | `e409173` | 2026-11-25 | Milestone 6 observability and runtime security | passed | recorded |
| v0.5.4 | `93b8b1f` | 2026-11-26 | IBM Carbon frontend restyle; antislop gate closed | passed, smoke green | pipeline green; host record not read |

## v0.5.4 notes

- Merged as a squash, so `93b8b1f` is a new commit. Its tree
  (`5d5d97f`) is byte-identical to the `577732b` tree that was verified
  locally before the merge, so the tested artifact and the deployed one match.
- Staging confirmed by inspection of the served build, not only by the check:
  `theme-color` changed from `#003512` to `#161616`, the bundle hash changed,
  and the stylesheet now carries `--accent: #0f62fe`, `--brand-deep: #161616`
  and `--radius-card: 0`.
- The production promote stage is inside the tag build, which completed
  successful after ~20 minutes (the full pipeline length, not a partial run).
  The host's own `last-deployment.txt` was **not** read, because the operator
  account has no SSH key on this workstation. Record it when access is
  available.

## Open item: production has no public hostname

`deploy/host-proxy/` contains only `staging.conf`. Its README states that a
production hostname needs its own server block pointing at `127.0.0.1:8092`,
and that block does not exist yet. Production therefore runs on the host but is
reached directly rather than through a public name. This is a deployment gap
predating v0.5.4, not a regression in it, and it needs a decision rather than a
silent fix.
