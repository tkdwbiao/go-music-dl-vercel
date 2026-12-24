"""Verify the hosted app against an empty, disposable PostgreSQL database."""

import contextlib
import http.cookiejar
import json
import os
import socket
import subprocess
import sys
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request


@contextlib.contextmanager
def start(binary, dsn, *, seed=False):
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        port = listener.getsockname()[1]
    base = f"http://127.0.0.1:{port}"
    env = dict(os.environ, PORT=str(port), DATABASE_URL=dsn,
               VERCEL="0", VERCEL_ENV="production",
               MUSIC_DL_COOKIE_ENCRYPTION_KEY="test-only-key-with-at-least-32-bytes")
    for name in ("MUSIC_DL_ADMIN_USERNAME", "MUSIC_DL_SITE_PASSWORD", "MUSIC_DL_ADMIN_SESSION_SECRET"):
        env.pop(name, None)
    if seed:
        env.update(MUSIC_DL_ADMIN_USERNAME="test-admin", MUSIC_DL_SITE_PASSWORD="test-password",
                   MUSIC_DL_ADMIN_SESSION_SECRET="test-session-signing-key")
    with tempfile.TemporaryFile() as log, subprocess.Popen([binary], env=env, stdout=log, stderr=log) as process:
        try:
            for _ in range(80):
                try:
                    with urllib.request.urlopen(base + "/music/healthz", timeout=2) as response:
                        if json.load(response)["status"] == "ok":
                            break
                except urllib.error.URLError:
                    if process.poll() is not None:
                        log.seek(0)
                        raise RuntimeError(log.read().decode(errors="replace")) from None
                    time.sleep(0.2)
            else:
                raise RuntimeError("Hosted application did not become healthy")
            yield base
        finally:
            process.terminate()
            process.wait(timeout=8)


def request(client, base, path, data=None, *, form=False):
    headers = {"Accept": "application/json"}
    payload = None
    if data is not None:
        headers["Content-Type"] = "application/x-www-form-urlencoded" if form else "application/json"
        payload = (urllib.parse.urlencode(data) if form else json.dumps(data)).encode()
    with client.open(urllib.request.Request(base + path, data=payload, headers=headers), timeout=12) as response:
        if form:
            assert urllib.parse.urlsplit(response.url).path.rstrip("/") == "/music"
            return None
        return json.load(response)


def main():
    binary = sys.argv[1]
    dsn = os.environ["MUSIC_DL_TEST_POSTGRES_URL"]
    client = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
    with start(binary, dsn, seed=True) as first, start(binary, dsn) as second:
        request(client, first, "/music/login", {"username": "test-admin", "password": "test-password"}, form=True)
        settings = request(client, first, "/music/settings")
        request(client, first, "/music/settings", dict(settings, webPageSize=60))
        request(client, first, "/music/cookies", {"test-first": "TEST=value"})
        request(client, second, "/music/cookies", {"test-second": "TEST=other"})
        playlist = request(client, first, "/music/collections", {"name": "PostgreSQL smoke test"})
        songs = f"/music/collections/{playlist['id']}/songs"
        request(client, first, songs, {"id": "smoke", "source": "test", "name": "Test metadata"})
        assert request(client, second, "/music/settings")["webPageSize"] == 60
        assert request(client, second, "/music/cookies") == {"test-first": "TEST=value", "test-second": "TEST=other"}
        assert len(request(client, second, songs)) == 1
        request(client, first, "/music/cookies", {"test-first": ""})
    with start(binary, dsn) as restarted:
        assert request(client, restarted, "/music/settings")["webPageSize"] == 60
        assert request(client, restarted, "/music/cookies") == {"test-second": "TEST=other"}
        assert request(client, restarted, "/music/collections")[0]["id"] == playlist["id"]
        assert len(request(client, restarted, songs)) == 1
    print("PostgreSQL smoke test passed across instances and restart without administrator bootstrap variables.")


if __name__ == "__main__":
    main()
