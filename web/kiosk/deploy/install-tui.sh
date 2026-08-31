#!/usr/bin/env bash
#
# Install the Go TUI kiosk on a Raspberry Pi. Builds the arm64 binary on the
# dev machine (make build-arm64), copies it + the unit + a config, enables
# the systemd service, and starts it on tty1.
#
# Usage:  ./install-tui.sh [pi-user@pi-host]
#   (default: pi@raspberrypi.local)
set -euo pipefail

PI_HOST="${1:-pi@raspberrypi.local}"
BIN="bin/prayer-times-arm64"
SERVICE="prayer-times-kiosk"

# --- 1. Build (arm64) ------------------------------------------------------
echo "==> Building arm64 binary"
make build-arm64

if [ ! -f "${BIN}" ]; then
  echo "ERROR: build produced no ${BIN}" >&2
  exit 1
fi

# --- 2. Copy to the Pi -----------------------------------------------------
echo "==> Copying to ${PI_HOST}"
scp "${BIN}" "${PI_HOST}:/tmp/prayer-times"
scp "kiosk/deploy/prayer-times-kiosk.service" "${PI_HOST}:/tmp/${SERVICE}.service"

# --- 3. Install on the Pi ---------------------------------------------------
ssh "${PI_HOST}" bash -s <<'REMOTE'
set -euo pipefail
sudo install -m 0755 /tmp/prayer-times /usr/local/bin/prayer-times
sudo install -m 0644 /tmp/prayer-times-kiosk.service /etc/systemd/system/
sudo mkdir -p /etc/prayer-times
if [ ! -f /etc/prayer-times/config.toml ]; then
  echo "WARNING: no /etc/prayer-times/config.toml yet — defaults will be used (Elk Grove/ISNA)."
fi
sudo systemctl daemon-reload
sudo systemctl enable prayer-times-kiosk
sudo systemctl restart prayer-times-kiosk
rm -f /tmp/prayer-times /tmp/prayer-times-kiosk.service
REMOTE

echo ""
echo "==> Done. The kiosk should appear on tty1 shortly."
echo "    Status:  ssh ${PI_HOST} 'systemctl status prayer-times-kiosk'"
echo "    Logs:    ssh ${PI_HOST} 'journalctl -u prayer-times-kiosk -f'"
echo "    Config:  ssh ${PI_HOST} 'sudo nano /etc/prayer-times/config.toml'"
