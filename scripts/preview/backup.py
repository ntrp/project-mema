#!/usr/bin/env python3
"""Rehearse the admin backup API on two disposable preview installations."""

import argparse
import hashlib
import json
import secrets
import time

from exercise import Preview, require


BACKUPS = "/api/system/backups"


def create_archive(app, passphrase):
    app.request(BACKUPS, {"passphrase": "short"}, expected_status=400)
    require(not json.loads(app.request(BACKUPS)).get("job"), "Invalid passphrase started a job")
    job = json.loads(app.request(BACKUPS, {"passphrase": passphrase}, expected_status=202))
    path = f"{BACKUPS}/{job['id']}"
    deadline = time.monotonic() + 90
    while True:
        require(passphrase not in json.dumps(job), "Backup job exposed its passphrase")
        if job["status"] == "ready":
            break
        require(job["status"] == "running", "Backup creation failed")
        require(time.monotonic() < deadline, "Backup creation timed out")
        time.sleep(0.25)
        job = json.loads(app.request(path))
    latest = json.loads(app.request(BACKUPS))["job"]
    require(latest["id"] == job["id"] and latest["status"] == "ready", "Missing latest backup job")
    archive = app.request(path + "/download", expected_status=200)
    require(archive, "Backup download is empty")
    return archive, path


def upload(app, archive, passphrase, status, *, digest=None, confirm="RESTORE"):
    # Keep both the file and passphrase on stdin, out of command lines and logs.
    boundary = secrets.token_hex(24)
    fields = {"passphrase": passphrase}
    action = "preview"
    if digest is not None:
        fields.update(digest=digest, confirm=confirm)
        action = "restore"
    header = f'--{boundary}\r\nContent-Disposition: form-data; name='
    parts = [f'{header}"{key}"\r\n\r\n{value}\r\n'.encode() for key, value in fields.items()]
    parts.extend((
        f'{header}"file"; filename="preview.mema"\r\nContent-Type: application/octet-stream\r\n\r\n'.encode(),
        archive, f"\r\n--{boundary}--\r\n".encode(),
    ))
    data = app.request(f"{BACKUPS}/{action}", b"".join(parts), expected_status=status,
                       content_type=f"multipart/form-data; boundary={boundary}")
    require(passphrase.encode() not in data, f"Backup {action} exposed its passphrase")
    return data


def preview(app, archive, passphrase, provider_key, allowed):
    body = upload(app, archive, passphrase, 200)
    require(provider_key.encode() not in body, "Preview contained a provider credential")
    details = json.loads(body)
    require(details["canRestore"] is allowed, "Unexpected restore eligibility")
    require(details["version"] == 1 and details["createdAt"] and details["setupComplete"],
            "Missing backup metadata")
    require(details["users"] == 2 and details["mediaItems"] == 1 and details["libraryFolders"] == 2
            and details["profiles"] > 0 and details["providers"] > 0, "Incorrect preview counts")
    require(details["digest"] == hashlib.sha256(archive).hexdigest(), "Preview digest does not match")
    return details["digest"]


def check_access(source, viewer, job_path, archive, passphrase, digest):
    visitor = Preview(source.compose, "/tmp/visitor")
    for expected in (401, 403):
        if expected == 403:
            visitor.api("/auth/login", viewer)
        visitor.request(BACKUPS, expected_status=expected)
        visitor.request(BACKUPS, {"passphrase": passphrase}, expected_status=expected)
        visitor.request(job_path, expected_status=expected)
        visitor.request(job_path + "/download", expected_status=expected)
        upload(visitor, archive, passphrase, expected)
        upload(visitor, archive, passphrase, expected, digest=digest)


def check_rejections(app, archive, passphrase, digest):
    invalid = archive[:-1] + bytes([archive[-1] ^ 1])
    wrong = secrets.token_hex(24)
    upload(app, archive, wrong, 400)
    upload(app, archive, wrong, 400, digest=digest)
    upload(app, invalid, passphrase, 400)
    upload(app, invalid, passphrase, 400, digest=digest)
    upload(app, archive, passphrase, 400, digest=secrets.token_hex(32))
    upload(app, archive, passphrase, 400, digest=digest, confirm="CANCEL")
    require(app.api("/auth/session")["authenticated"], "A rejected restore removed the admin")
    require(not app.api("/setup")["completed"], "A rejected restore modified setup")


def check_sessions(app, original_session, bootstrap_session):
    for saved in (bootstrap_session, original_session):
        app.execute("sh", "-c", 'cat > "$1"', "sh", app.cookie_jar, data=saved)
        require(not app.api("/auth/session")["authenticated"], "Restore retained a login session")


def check_events(app, passphrase, provider_key, *, restored):
    body = app.request("/api/system/events")
    require(passphrase.encode() not in body and provider_key.encode() not in body,
            "System event exposed backup credentials")
    events = json.loads(body)["events"]
    require(any("restore" in event["message"].lower() and (event["severity"] == "info") == restored
                for event in events), "Missing restore event")


def exercise_backup(source, target):
    source.start()
    provider_key = secrets.token_hex(20)
    admin, folder = source.app.install(api_key=provider_key)
    movie, video = source.app.import_movie(folder)
    viewer = {"username": "viewer", "password": secrets.token_hex(18)}
    source.app.api("/settings/users", {**viewer, "role": "user"})
    original_session = source.app.execute("cat", source.app.cookie_jar)
    passphrase = secrets.token_hex(24)
    archive, path = create_archive(source.app, passphrase)
    for value in (provider_key, passphrase, admin["password"], viewer["password"], "Preview metadata"):
        require(value.encode() not in archive, "Downloaded archive contained plaintext records")
    digest = preview(source.app, archive, passphrase, provider_key, False)
    check_access(source, viewer, path, archive, passphrase, digest)
    upload(source.app, archive, passphrase, 409, digest=digest)
    check_events(source.app, passphrase, provider_key, restored=False)
    source.app.playback(movie, video)
    print("Encrypted backup, access checks and populated-target refusal passed.", flush=True)

    source.compose("stop", "app")
    source.copy_media_to(target)
    target.start()
    app = target.app
    require(app.api("/setup")["bootstrapRequired"], "Restore target was already populated")
    temporary = {"username": "temporary", "password": secrets.token_hex(18)}
    app.api("/setup/bootstrap", temporary)
    bootstrap_session = app.execute("cat", app.cookie_jar)
    # A preview on another installation cannot authorize the target restore.
    upload(app, archive, passphrase, 400, digest=digest)
    digest = preview(app, archive, passphrase, provider_key, True)
    check_rejections(app, archive, passphrase, digest)
    upload(app, archive, passphrase, 204, digest=digest)
    check_sessions(app, original_session, bootstrap_session)
    app.request("/api/auth/login", temporary, expected_status=401)
    app.api("/auth/login", admin)
    check_events(app, passphrase, provider_key, restored=True)
    app.playback(movie, video)
    print("Restore validated the archive and replaced the temporary admin without sessions.", flush=True)

    target.compose("stop", "app", "postgres")
    target.start()
    app.playback(movie, video)
    users = app.api("/settings/users")["users"]
    require({u["username"] for u in users} == {admin["username"], viewer["username"]},
            "Restored accounts differ from the source")
    saved = target.compose("exec", "-T", "postgres", "psql", "-U", "media_manager",
                           "-d", "media_manager", "-XAtq", "-v", "ON_ERROR_STOP=1",
                           "-c", "select api_key from app.metadata_providers where type = 'tmdb'")
    require(saved.strip() == provider_key.encode(), "Lost the restored provider credential")
    print("Restart preserved accounts, provider credential, setup and playable media.", flush=True)


def main():
    from smoke import installations

    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", help="reuse a local preview image instead of building")
    args = parser.parse_args()
    with installations(args.image) as pair:
        exercise_backup(*pair)


if __name__ == "__main__":
    main()
