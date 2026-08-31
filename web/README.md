# Prayer Times Wall Display

An always-on, wall-mounted prayer times display for the household. Built with Expo (SDK 57) targeting a kiosk web app on a Raspberry Pi with a 4:3 screen.

## Features

- **Countdown panel** — huge countdown to the next prayer (ticking every second), next prayer name, next prayer time, Gregorian + Hijri date/time header
- **Schedule panel** — today's five daily prayers (Fajr, Dhuhr, Asr, Maghrib, Isha), next prayer highlighted
- **Settings panel** — calculation method (13 adhan methods), madhab (Shafi/Hanafi), location (lat/lon), timezone (full IANA picker), "Use Current Location (GPS)"
- **Carousel navigation** — horizontal pager with indicator dots (no tab bar)
- **Dark, high-contrast theme** — readable from across the room, night-friendly
- **Fully offline** — all prayer-time calculation is client-side via `adhan`, no backend, no API calls

## Development

```bash
pnpm install
pnpm web          # dev server (web)
pnpm test         # vitest unit tests (26)
pnpm lint         # expo lint
pnpm typecheck    # tsc --noEmit
```

## Build (kiosk)

```bash
pnpm exec expo export --platform web   # outputs to dist/
```

Serve `dist/` with any static server, e.g.:

```bash
cd dist && python3 -m http.server 8080
```

## Deploy on Raspberry Pi (kiosk mode)

The `deploy/` directory has a complete zero-touch setup:

```bash
# 1. Build the static web app (on the dev machine)
pnpm exec expo export --platform web   # → dist/

# 2. Copy the repo to the Pi, then on the Pi:
./deploy/install.sh
```

This installs the app to `/opt/prayer-times/` and a systemd service that
serves it and launches Chromium in kiosk mode on the attached display,
with auto-start on boot + crash recovery. Full details: `deploy/README.md`.

## Tech

- Expo SDK 57 · expo-router · react-native-web
- `adhan` v4.4.4 (client-side prayer time calculation)
- `Intl` islamic calendar (Hijri date) · `Intl.supportedValuesOf` (IANA timezones)
- Vitest (unit tests, ≥80% coverage on `src/lib/`)

## Docs

- `docs/spec.md` — requirements & success criteria
- `tasks/plan.md` / `tasks/todo.md` — implementation plan & task list
