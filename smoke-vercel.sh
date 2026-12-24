#!/usr/bin/env bash
set -euo pipefail

binary=$1
server_log=$(mktemp)
PORT=18080 VERCEL=1 MUSIC_DL_ADMIN_USERNAME=ci-admin \
  MUSIC_DL_SITE_PASSWORD=ci-test-password MUSIC_DL_ADMIN_SESSION_SECRET=ci-test-session-secret \
  "$binary" >"$server_log" 2>&1 &
server_pid=$!
trap 'kill "$server_pid" 2>/dev/null || true; wait "$server_pid" 2>/dev/null || true; rm -f "$server_log"' EXIT

url=http://127.0.0.1:18080
if ! curl --fail --silent --retry-connrefused --retry 4 --retry-delay 1 --max-time 5 "$url/music/healthz" >/dev/null; then
  cat "$server_log" >&2
  exit 1
fi

login_html=$(curl --fail --silent --show-error --max-time 5 --location "$url/music/setup")
[[ "$login_html" == *'action="/music/login"'* ]]
[[ "$login_html" == *'Go Music DL'* ]]
login_headers=$(curl --fail --silent --show-error --max-time 5 --dump-header - --output /dev/null \
  --data 'username=ci-admin&password=ci-test-password&next=/music' "$url/music/login")
session=$(printf '%s\n' "$login_headers" | sed -n 's/^Set-Cookie: \(music_dl_session=[^;]*\).*/\1/p')
[[ -n "$session" ]]
home_html=$(curl --fail --silent --show-error --max-time 10 --location --cookie "$session" "$url/music")
[[ "$home_html" == *'web-search-label'* && "$home_html" == *'viewport-fit=cover'* ]]
style=$(curl --fail --silent --show-error --max-time 5 --cookie "$session" "$url/music/style.css")
[[ "$style" == *'--web-canvas:'* ]]
curl --fail --silent --show-error --max-time 5 --cookie "$session" --header 'Accept: application/json' "$url/music/cookies" >/dev/null
