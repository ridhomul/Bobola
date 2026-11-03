# ADR-0013: Profile photo upload and storage

- **Status:** Accepted
- **Date:** 2026-11-03
- **Supersedes:** none

## Context

The PRD lists Profile Photo as a Player attribute but does not define its
representation. [ADR-0011](0011-player-match-domain-values.md) left profile
photo to G6, and the Milestone 2 plan said no upload service would be added
unless approved.

The product owner approved a profile-photo upload. The design must not add a
sixth domain service, must keep the Player domain boundary, and must be
replaceable when the deployment moves to Azure.

## Decision

The Player service owns the profile photo. There is no separate media service.

### Storage

- Store one normalized JPEG per player on a local filesystem directory.
- In Compose, mount a named volume at `/app/data/profile-photos` and set
  `PROFILE_PHOTO_DIR` to that path.
- The database stores only `profile_photo_path`, the filename
  `<player-uuid>.jpg`. The file itself is not stored in PostgreSQL.
- Use a small storage interface so the local store can be replaced by Azure
  Blob Storage in the deployment milestone without changing the handlers.
- Deleting a player photo removes the database reference and then the file. A
  missing file is not an error.
- Archiving a player does not delete the photo.

### Upload and normalization

- `PUT /api/v1/players/{id}/photo` accepts `multipart/form-data` with one
  `file` part.
- Maximum request file size is 5 MiB.
- Accept JPEG and PNG only. Reject SVG, GIF, WebP, and unknown formats.
- Dimensions must be 64–4096 pixels on each side.
- Decode, draw onto a white background, and re-encode as JPEG quality 85. This
  normalizes the format and strips EXIF and other embedded metadata.
- Reject malformed files and decompression bombs by checking `DecodeConfig`
  before decoding.
- `GET /api/v1/players/{id}/photo` serves the normalized JPEG with
  `Content-Type: image/jpeg`, `X-Content-Type-Options: nosniff`, and a private
  cache policy.
- `DELETE /api/v1/players/{id}/photo` clears the reference and removes the
  file; it is idempotent.

The Player response includes `profile_photo_url` when a photo exists. The URL
is relative to the API origin: `/api/v1/players/{id}/photo`.

### Security

- Milestone 2 has no authentication. The upload and delete endpoints are
  local-only and must not be deployed. Milestone 3 protects upload and delete
  with the appropriate player update permission; view follows player read or
  own-profile rules.
- The client-supplied filename and content type are ignored. Only the decoded
  image bytes determine acceptance.
- File names are generated from the player UUID; no user path or extension is
  used.
- Files are written atomically with owner-only permissions.
- The photo directory is never served as a static directory. Files are served
  only through the player-scoped endpoint.
- Do not log image bytes, original filenames, or photo URLs in a way that
  exposes personal data.

### Backup and restore

The profile-photo volume is part of the production backup scope. Backups must
be encrypted and copied off-host with the database backups. The current backup
runbook destination and encryption tool are `[VERIFY]`.

## Consequences

- The Player service image contains the photo store and image processing.
- The upload endpoint adds multipart handling, CPU for decode/re-encode, and a
  persistent volume.
- Azure Blob can replace the local store behind the interface; the database
  stores a logical filename, not an Azure-specific URL.
- Serving photos through the Player service is simple but adds load; a CDN can
  be added later without changing the URL contract.
- Milestone 2 remains local-only and synthetic-data-only.

## Alternatives considered

- **Separate media service:** a sixth service, new deployment unit, and new
  cross-service validation. Rejected for this scope.
- **Store bytes in PostgreSQL:** simpler deployment, but bloats the Player
  database and backup path. Rejected.
- **External URL only:** no upload, no storage, but it does not meet the
  approved upload requirement.
- **Azure Blob immediately:** production-shaped, but requires an Azure
  dependency and local emulator before deployment. Deferred behind the storage
  interface.
- **Accept any image type:** simpler, but SVG and malformed inputs are unsafe.
  Rejected.

## References

- [ADR-0007](0007-schema-conventions.md)
- [ADR-0009](0009-error-schema.md)
- [ADR-0011](0011-player-match-domain-values.md)
- [Backup and restore](../operations/backup-restore.md)
