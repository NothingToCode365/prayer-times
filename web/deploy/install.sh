#!/usr/bin/env bash
#
# Install the prayer-times kiosk on a Raspberry Pi (or any Debian-ish Linux
# with Chromium + systemd). Run from the repo root ON the Pi:
#
#   ./deploy/install.sh
#
# What it does:
#   1. Copies this repo's dist/ (static web build) to /opt/prayer-times/
#   2. Installs a systemd service that serves dist/ AND launches Chromium
#      in kiosk mode pointing at it
#   3. Enables the service to start on boot with crash recovery (Restart=always)
#
set -euo pipefail

APP_DIR="/opt/prayer-times"
DIST_SRC="${1:-dist}"          # override: ./deploy/install.sh /path/to/dist
SERVICE="prayer-times-kiosk"

echo "==> Prayer-times kiosk installer"
echo "    dist source: ${DIST_SRC}"
echo "    target dir : ${APP_DIR}"

# --- 1. Validate dist -------------------------------------------------------
if [ ! -d "${DIST_SRC}" ] || [ ! -f "${DIST_SRC}/index.html" ]; then
  echo "ERROR: '${DIST_SRC}' is not a valid Expo web export (no index.html)."
  echo "       Build it first: pnpm exec expo export --platform web"
  exit 1
fi

# --- 2. Check prerequisites -------------------------------------------------
if ! command -v chromium >/dev/null 2>&1 && ! command -v chromium-browser >/dev/null 2>&1; then
  echo "WARNING: chromium not found. Install it:"
  echo "  sudo apt install chromium"
fi
if command -v systemctl >/dev/null 2>&1; then
  echo "    systemd detected."
else
  echo "ERROR: systemd not found. This script targets systemd-based OSes (Raspberry Pi OS)."
  exit 1
fi

# --- 3. Copy app ------------------------------------------------------------
echo "==> Installing app to ${APP_DIR}"
sudo mkdir -p "${APP_DIR}"
# Preserve dist structure; clear old build to avoid stale assets.
sudo rsync -a --delete "${DIST_SRC}/" "${APP_DIR}/"
echo "    installed $(find "${APP_DIR}" -type f | wc -l) files"

# --- 4. Install systemd unit ------------------------------------------------
echo "==> Installing systemd unit"
sudo cp "deploy/prayer-times-kiosk.service" "/etc/systemd/system/${SERVICE}.service"
sudo systemctl daemon-reload
sudo systemctl enable "${SERVICE}"
sudo systemctl restart "${SERVICE}"

echo ""
echo "==> Done. Kiosk should appear on the attached display shortly."
echo "    Check status:  systemctl status ${SERVICE}"
echo "    View logs:     journalctl -u ${SERVICE} -f"
echo "    Stop kiosk:    sudo systemctl stop ${SERVICE}"
echo "    Reopen app:    http://$(hostname -I | awk '{print $1}'):8080"
