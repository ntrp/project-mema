#!/usr/bin/env python3
"""Exercise a fresh preview and restore it into a second Compose project."""

import argparse
import os
import secrets
import subprocess
import sys
import tempfile
from contextlib import ExitStack, contextmanager
from pathlib import Path

from exercise import Preview, require


ROOT = Path(__file__).resolve().parents[2]


def run(*args, env=None, data=None, capture=False):
    return subprocess.run(
        args, check=True, input=data, cwd=ROOT, env=env,
        stdout=subprocess.PIPE if capture else None,
    ).stdout


class Installation:
    def __init__(self, project, volume, image):
        self.volume = volume
        self.image = image
        self.env = {
            **os.environ,
            "COMPOSE_FILE": os.pathsep.join(("compose.preview.yml", "scripts/preview/compose.test.yml")),
            "COMPOSE_PROJECT_NAME": project,
            "COMPOSE_DISABLE_ENV_FILE": "1",
            "MEMA_DB_PASSWORD": secrets.token_hex(24),
            "PREVIEW_FIXTURE_VOLUME": volume,
            "PREVIEW_TEST_IMAGE": image,
        }
        self.app = Preview(self.compose)

    def compose(self, *args, data=None):
        return run("docker", "compose", *args, env=self.env, data=data, capture=args[0] == "exec")

    def start(self, *services):
        self.compose("up", "--wait", "--wait-timeout", "90", "--no-build", *services)

    def recovery(self, command, folder):
        run(sys.executable, "-B", "scripts/recovery/manage.py", command, folder, env=self.env)

    def copy_media_to(self, target):
        # The generated film is small enough to pipe through memory.
        tar = ("docker", "run", "--rm", "--pull=never", "--network=none", "--entrypoint=tar")
        snapshot = run(*tar, "-v", f"{self.volume}:/data:ro", self.image,
                       "-C", "/data", "-cf", "-", ".", capture=True)
        run(*tar, "-i", "-v", f"{target.volume}:/data", self.image,
            "-C", "/data", "-xf", "-", data=snapshot)


@contextmanager
def installations(image):
    token = "mema-smoke-" + secrets.token_hex(8)
    with ExitStack() as cleanup:
        if not image:
            image = token + ":local"
            Installation(token, token + "-media", image).compose("build", "app")
            cleanup.callback(run, "docker", "image", "rm", image)
        else:
            run("docker", "image", "inspect", "--format", "{{.Id}}", image)
        pair = []
        for project in (token, token + "-restore"):
            volume = project + "-media"
            run("docker", "volume", "create", volume)
            cleanup.callback(run, "docker", "volume", "rm", volume)
            stack = Installation(project, volume, image)
            cleanup.callback(stack.compose, "down", "--volumes")
            pair.append(stack)
        yield pair


def main():
    from backup import exercise_backup

    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", help="reuse an existing local app image instead of building")
    args = parser.parse_args()
    with tempfile.TemporaryDirectory() as work, installations(args.image) as pair:
        source, target = pair
        source.start()
        admin, folder = source.app.install()
        movie, video = source.app.import_movie(folder)
        source.app.playback(movie, video)
        print("Fresh setup, scan, import, range request and video decoding passed.", flush=True)

        source.compose("stop", "app", "postgres")
        source.start()
        source.app.playback(movie, video)
        print("Restart preserved the session, library and playable movie.", flush=True)
        source.compose("stop", "app")

        backup = Path(work) / "backup"
        source.recovery("backup", backup)
        source.copy_media_to(target)
        source.recovery("drill", backup)
        target.start("postgres")
        target.recovery("restore", backup)
        target.start()
        require(not target.app.api("/setup")["bootstrapRequired"], "Admin was not restored")
        target.app.api("/auth/login", admin)
        target.app.playback(movie, video)
        providers = target.app.api("/settings/metadata-providers")["providers"]
        require(any(p["name"] == "Preview metadata" and p["apiKeySet"] for p in providers),
                "Lost provider configuration")
        print("Recovery preserved admin login, setup, credentials and playable media.", flush=True)

        with installations(source.image) as backup_pair:
            exercise_backup(*backup_pair)


if __name__ == "__main__":
    main()
