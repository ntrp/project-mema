"""Drive the real preview API inside the private Compose network."""

import json
import secrets


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


class Preview:
    def __init__(self, compose, cookie_jar="/tmp/session"):
        self.compose = compose
        self.cookie_jar = cookie_jar

    def execute(self, *args, data=None):
        return self.compose("exec", "-T", "app", *args, data=data)

    def request(self, path, body=None, method=None, byte_range=None, *,
                content_type="application/json", expected_status=None):
        args = ["curl", "-sS", "--noproxy", "*", "--max-time", "30", "-w", "\\n%{http_code}",
                "-b", self.cookie_jar, "-c", self.cookie_jar]
        if method:
            args.extend(["-X", method])
        if byte_range:
            args.extend(["--range", byte_range])
        data = None
        if body is not None:
            args.extend(["-H", f"Content-Type: {content_type}", "--data-binary", "@-"])
            data = body if isinstance(body, bytes) else json.dumps(body).encode()
        raw = self.execute(*args, f"http://127.0.0.1:18080{path}", data=data)
        result, status = raw.rsplit(b"\n", 1)
        allowed = (206,) if byte_range else (200, 201, 204)
        if expected_status is not None:
            allowed = (expected_status,)
        require(int(status) in allowed, f"{path} returned HTTP {status.decode()}, expected {allowed}")
        return result

    def api(self, path, body=None, method=None):
        data = self.request("/api" + path, body, method)
        return json.loads(data) if data else None

    def install(self, api_key="fixture-only"):
        require(b"<html" in self.request("/"), "The built web app was not served")
        require(self.api("/setup")["bootstrapRequired"], "Expected an empty installation")
        admin = {"username": "preview", "password": secrets.token_hex(18)}
        self.api("/setup/bootstrap", admin)
        settings = "/settings/metadata-providers"
        tmdb = next(p for p in self.api(settings)["providers"] if p["type"] == "tmdb")
        self.api(f"{settings}/{tmdb['id']}", {
            "name": "Preview metadata", "type": "tmdb", "enabled": True,
            "priority": 1, "apiKey": api_key, "fallbackEnabled": False,
            "baseUrl": "http://metadata:8080",
        }, "PUT")
        for kind in ("movie", "series"):
            self.api("/settings/library/folder-options", {"parentPath": "/data", "name": kind})
            folder = self.api("/settings/library/folders", {
                "path": f"/data/{kind}", "kind": kind, "manual": True,
            })["folder"]
            if kind == "movie":
                movie_root = folder["id"]
        for step in ("roots", "tmdb", "indexer", "downloadClient"):
            skip = step in ("indexer", "downloadClient")
            result = self.api("/setup/step", {"id": step, "skip": skip})
            saved = next(s for s in result["steps"] if s["id"] == step)
            require(saved["skipped"] == skip and saved["ok"] != skip, f"{step} failed")
        require(result["completed"], "Setup did not complete")
        providers = self.api("/settings/subtitle-provider-catalog")["providers"]
        require(providers and all(p["runtimeStatus"] == "supported" and
                                  p["key"] not in ("mock", "whisperai") for p in providers),
                "Production offered unavailable subtitle providers")
        return admin, movie_root

    def import_movie(self, folder):
        path = "/data/movie/Preview (2026).mp4"
        self.execute("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=128x96:rate=12",
                     "-t", "1", "-c:v", "libx264", "-movflags", "+faststart", path)
        original = self.execute("cat", path)
        scan = self.api(f"/settings/library/folders/{folder}/scan", method="POST")
        require(len(scan["items"]) == 1, "Expected exactly one movie in the scan")
        profile = self.api("/settings/profiles")["profiles"][0]
        match = {
            "mediaKind": "movie", "title": "Preview", "year": 2026,
            "qualityProfileId": profile["id"], "monitored": False,
            "monitorMode": "only_media", "minimumAvailability": "released",
        }
        result = self.api(f"/settings/library/scans/{scan['id']}/import", {
            "items": [{"itemId": scan["items"][0]["id"], "match": match}],
        })
        require(result["importedCount"] == 1, "No movie imported")
        return result["mediaItems"][0]["id"], original

    def playback(self, movie, original):
        require(self.api("/auth/session")["authenticated"], "Lost admin session")
        require(self.api("/setup")["completed"], "Lost setup state")
        media = next(item for item in self.api("/media/items")["items"] if item["id"] == movie)
        require(media["title"] == "Preview", "Unexpected restored title")
        file_id = media["files"][0]["fileId"]
        path = f"/api/media/items/{movie}/files/stream?fileId={file_id}"
        require(self.request(path, byte_range="32-127") == original[32:128], "Seek failed")
        stream = self.request(path)
        require(stream == original, "Streamed bytes differ from the imported file")
        self.execute("ffmpeg", "-v", "error", "-xerror", "-i", "pipe:0", "-map", "0:v",
                     "-f", "null", "-", data=stream)
