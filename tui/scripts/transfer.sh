#!/bin/bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
host="${PI_HOST:-pi3}"

if [[ ! -f "$root/main" ]]; then
  echo "missing $root/main; run scripts/build.sh first" >&2
  exit 1
fi

scp "$root/main" "$host:/home/pi/main.new"
scp "$root/systemd/prayer-times.service" "$host:/tmp/prayer-times.service"

# Allocate a TTY so sudo can prompt for a password over SSH.
ssh -t "$host" 'set -e
sudo cp /tmp/prayer-times.service /etc/systemd/system/prayer-times.service
sudo systemctl daemon-reload
sudo systemctl stop prayer-times 2>/dev/null || true
pkill -x main || true
mv /home/pi/main.new /home/pi/main
chmod +x /home/pi/main
sudo systemctl enable --now prayer-times
'
