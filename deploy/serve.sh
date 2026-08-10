#!/usr/bin/env bash
#
# Serves the static prayer-times build and opens Chromium in kiosk mode.
# Runs as a systemd service (prayer-times-kiosk.service).
#
# The static server is Python's http.server (stdlib, no deps). Chromium
# gets a tuned kiosk flag set: no dialogs, no updates, no swipe-back,
# no screen blanking. The LCD must stay on 24/7.
set -euo pipefail

APP_DIR="/opt/prayer-times"
PORT="${PORT:-8080}"
URL="http://localhost:${PORT}"

# --- Static server ---------------------------------------------------------
# Start in background; kill on exit so systemd sees a clean stop.
python3 -m http.server "${PORT}" --bind 127.0.0.1 --directory "${APP_DIR}" &
SERVER_PID=$!
trap 'kill ${SERVER_PID} 2>/dev/null || true' EXIT

# Wait for the server to come up (max ~5s).
for _ in $(seq 1 25); do
  if curl -sf "${URL}" >/dev/null 2>&1; then
    break
  fi
  sleep 0.2
done

# --- Kiosk browser ---------------------------------------------------------
CHROMIUM="$(command -v chromium || command -v chromium-browser || true)"
if [ -z "${CHROMIUM}" ]; then
  echo "ERROR: chromium not found; install it: sudo apt install chromium" >&2
  exit 1
fi

# Tune the display for 24/7 kiosk use.
xset s off -display "${DISPLAY}" 2>/dev/null || true     # no screensaver
xset -dpms -display "${DISPLAY}" 2>/dev/null || true     # no DPMS blanking
xset s noblank -display "${DISPLAY}" 2>/dev/null || true

exec "${CHROMIUM}" \
  --kiosk \
  --noerrdialogs \
  --disable-translate \
  --no-first-run \
  --disable-infobars \
  --check-for-update-interval=31536000 \
  --overscroll-history-navigation=0 \
  --disable-pinch \
  --autoplay-policy=no-user-gesture-required \
  "${URL}"
