# Backup and restore

- **Status:** Approved
- **Owner:** project owner
- **Approved:** 2026-11-03

## Objectives

| Objective | Value |
| --- | --- |
| Recovery point objective (RPO) | 24 hours |
| Recovery time objective (RTO) | 4 hours |
| Backup frequency | Daily |
| Backup retention | 30 days |
| Restore test | Weekly |
| Off-host copy | Required, encrypted |

These are operational recovery targets. They do not authorize deletion of
medical or contract records; record retention is governed by
[ADR-0006](../adr/0006-data-retention.md).

## Scope

Back up all five PostgreSQL databases and their roles:

- `fcos_player`
- `fcos_performance`
- `fcos_match`
- `fcos_medical`
- `fcos_contract`

Back up database roles and ownership with `pg_dumpall --globals-only`. Do not
back up application secrets in plaintext.

Back up the Player profile-photo volume
(`/app/data/profile-photos` in Compose). The database stores only the filename;
a database-only restore leaves `profile_photo_url` values pointing at missing
files.

## Procedure

1. Dump each database with `pg_dump` using a dedicated backup role.
2. Dump globals separately.
3. Archive the profile-photo volume.
4. Encrypt each dump and photo archive with an approved tool before it leaves
   the host.
5. Copy the encrypted set off-host.
6. Record a checksum and the backup timestamp.
7. Verify the job completed and alert on failure.

**Encryption tool: `age`.** Each artifact is encrypted with the owner's `age`
public key before it is written. The private key never exists on the deployment
host, so the host can create a backup but cannot read one. Keys must never be
committed to the repository.

The scripts are `tools/backup.sh` (runs on the host) and
`tools/restore-verify.sh` (runs where the private key is held). The backup
script refuses to run without a recipient, so an unencrypted backup cannot be
created by accident, and it prunes backups older than `BACKUP_KEEP_DAYS`
(default 30).

**Off-host destination remains `[VERIFY]`.** Until one is chosen, backups stay
on the host disk, where encryption protects them at rest but not against loss
of the host. Credential storage for the private key is likewise `[VERIFY]`; an
offline password manager is the intended shape.

## Restore procedure

1. Provision a clean PostgreSQL instance or volume.
2. Restore globals, then each database.
3. Restore the profile-photo volume to its configured location.
4. Start the services with migrations disabled until the restore is verified.
5. Run health checks and verify representative records and photos.
6. Record the restore duration and result.
7. Resume normal service.

A restore that has not been tested is not a backup. The weekly test restores
into a disposable environment, never over production.

## Security

- Backups contain medical, contract, and personal photo data. Encrypt at rest
  and in transit.
- Restrict backup access to the owner and the backup job identity.
- Do not log database contents, credentials, or encryption keys.
- Development and test restores use synthetic data only.
- A legal hold may require preserving backups beyond 30 days; that procedure is
  `[VERIFY]`.
- Profile photos are personal data. Restrict restore access and never use real
  photos in development or tests.

## Monitoring

Alert on failed backup jobs, missing daily backups, checksum failures, restore
test failures, and storage exhaustion. New Relic is the approved monitoring
backend.
