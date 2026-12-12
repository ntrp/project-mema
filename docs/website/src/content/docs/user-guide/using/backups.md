---
title: Backup and Recovery
description: Save an encrypted Mema snapshot and restore it during first-run setup.
---

An administrator can move a library to a fresh installation with an encrypted
`.mema` file. Keep a separate copy of the media, deployment configuration and
environment secrets. Restore the media at the same paths the app used before.

## Create and check a backup

1. Sign in as an administrator and open **System → Backups**. Use a local
   connection or HTTPS. The server receives the passphrase to encrypt the file.
2. Choose a unique passphrase of at least 12 characters and at most 256 UTF-8
   bytes. Confirm it and select **Create backup**. Store it separately in a
   password manager. Mema cannot recover a lost passphrase.
3. When the job finishes, select **Download backup**. Only the creating
   administrator can download it. The download expires after 15 minutes,
   when you start your next backup or when the server restarts.
4. Choose **Restore backup**, select the file, enter its passphrase and select
   **Preview backup**. Check the date, format version, setup status and record
   counts. You can preview on a populated installation. Close the dialog to
   finish the check.

Keep a verified copy off the host. Anyone with the file and passphrase can
read saved provider and download client credentials, password hashes, account
details and library history.

## Restore on a fresh installation

Use only a trusted backup. Start the same Mema release with a fresh database.
Resetting the setup wizard on a populated installation leaves its data in
place and does not make it eligible for restore. Keep the original installation
and your media copy intact until you have verified recovery.

1. Mount the copied files and check permissions. Stop the original instance
   before switching over. Integrations can resume immediately. For a rehearsal,
   isolate the new instance from live services and use disposable media copies.
2. Create a temporary administrator. On the **Library** step, select
   **Restore backup** before adding folders or changing any settings.
3. Preview the file and check its contents. Within 15 minutes, type
   `RESTORE` and select **Restore now**. Mema verifies the same file again,
   rechecks the target and replaces the temporary account and settings in a
   single database transaction.
4. Once recovery succeeds, restart Mema to apply restored logging and DLNA
   settings. Sign in with an administrator account from the backup. All
   previous sessions have ended. Verify library paths, playback, provider
   connections and downloads before retiring the old installation.

## Contents and compatibility

The snapshot includes users, settings, providers, indexers, download clients,
profiles, library folders, media records, history and schedules. It excludes
login sessions, search caches, job execution logs, the job queue, database
migration records and files on disk.

After recovery, downloads with an external client ID remain available for
status updates. Interrupted downloads without an ID, extractions and assembly
runs are marked as failed. Check the client for existing downloads before
retrying to avoid duplicate work.

Format 1 uses a versioned header, gzip compression and authenticated AES-256-GCM
encryption. A fresh salt and PBKDF2-HMAC-SHA256 with 600,000 iterations derive
the key. The creation time and format version are visible in the header.
The encrypted payload contains PostgreSQL COPY data and a fingerprint of
the application tables. Preview and restore require format 1, schema version
1 and a matching layout. Both validate the rows in temporary tables before
any replacement. An incompatible schema requires the matching release for
recovery.

## If something goes wrong

- Check the job message or **System → Events**. Retry a failed job after
  resolving the cause. An expired download requires a new backup.
- If preview fails, check the passphrase, file and Mema version. If confirmation
  expires, preview again. A rejected restore leaves the target data intact.
- If a connection drops during restore, check whether you can sign in with a
  restored account before retrying.
- The in-app limits are 128 MiB per encrypted file and 256 MiB expanded.
  For larger databases, follow the offline procedure in `docs/recovery.md`
  in your checkout. The command-line tools use a separate PostgreSQL archive
  format that contains plaintext secrets and requires encrypted storage.
