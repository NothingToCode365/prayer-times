# Kiosk Deployment (Raspberry Pi)

Turns the static build into an always-on wall display: Chromium in kiosk mode
on the attached screen, served locally, auto-starting on boot with crash
recovery. Zero-touch after setup.

## Layout

| File | Purpose |
|------|---------|
| `install.sh` | One-shot installer: copies `dist/` → `/opt/prayer-times/`, installs the systemd unit, enables + starts it |
| `prayer-times-kiosk.service` | systemd unit: serves the app AND launches Chromium kiosk; `Restart=always` |
| `serve.sh` | The actual service command: Python http.server + tuned Chromium kiosk flags |

## One-time setup on the Pi

```bash
# On the dev machine — build once
pnpm exec expo export --platform web        # → dist/

# Copy the repo (or just dist/ + deploy/) to the Pi, then on the Pi:
./deploy/install.sh

# Done. The kiosk appears on the attached display within ~10s.
```

The installer assumes:

- **Raspberry Pi OS (Debian) with systemd** and an X session for user `pi`
  (`DISPLAY=:0`)
- **Chromium** installed (`sudo apt install chromium`)
- The app lands in `/opt/prayer-times/`

## Verify

```bash
systemctl status prayer-times-kiosk        # active (running)
journalctl -u prayer-times-kiosk -f        # live logs
curl -s http://localhost:8080/ | head      # app served locally
```

## Operations

| Task | Command |
|------|---------|
| Stop the kiosk (e.g. to work on the Pi) | `sudo systemctl stop prayer-times-kiosk` |
| Start / restart | `sudo systemctl start / restart prayer-times-kiosk` |
| Update the app | rebuild on dev machine → `rsync -a --delete dist/ pi@<ip>:/opt/prayer-times/` (app hot-swaps; no service restart needed) |
| Access from the LAN | `http://<pi-ip>:8080/` |

## Notes

- **Port:** `8080` (override with `PORT=` in the unit if it conflicts).
- **Screen blanking:** `serve.sh` runs `xset s off` + `xset -dpms` so the
  LCD never blanks — it's a wall display.
- **Crash recovery:** `Restart=always` with a 3s delay; a broken loop is
  bounded by `StartLimitBurst=10` per 5 min.
- **Update flow:** the app is static files — `rsync` over the old build and
  the browser picks it up on next kiosk restart. For live updates you'd need
  to reload Chromium (F5 via remote control), which is out of scope.
- **If the kiosk won't start:** check `journalctl -u prayer-times-kiosk -n 50`;
  the most common causes are no X session for `pi` (headless boot) or
  Chromium not installed.
