#!/bin/bash
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"

scp "$root/main" pi3:/home/pi/main.new
scp "$root/systemd/prayer-times.service" pi3:/tmp/prayer-times.service

ssh pi3 'set -e
sudo cp /tmp/prayer-times.service /etc/systemd/system/prayer-times.service
sudo systemctl daemon-reload
sudo systemctl stop prayer-times 2>/dev/null || true
pkill -x main || true
mv /home/pi/main.new /home/pi/main
chmod +x /home/pi/main
sudo systemctl enable --now prayer-times'
