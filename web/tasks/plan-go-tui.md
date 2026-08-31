# Implementation Plan: Prayer-times Go TUI (kiosk)

## Overview

Replace the Expo web app as the kiosk display on the Raspberry Pi 3 with a
**Go terminal UI**. The web app stays as dev/preview only. The Pi 3 (1GB RAM,
VideoCore IV) cannot run modern Chromium reliably — a static Go binary on the
framebuffer console is instant, bulletproof, and near-zero overhead.

The app runs on tty1 (the Linux console) at boot: countdown to next prayer
(block-digit style), today's schedule, Hijri + Gregorian date. Config comes
from a flat file (`config.toml`) — no interactive settings screen (the web app
already has one; the kiosk is a wall display).

## Architecture Decisions

- **Go + `adhango`** (`github.com/mnadev/adhango`) — the official Go port of
  the adhan library we already verified in JS. Same Meeus-based math. MIT.
- **`go-hijri`** (`github.com/hablullah/go-hijri`) — Umm al-Qura calendar,
  matches our `Intl` output (2020-01-01 → 1441-05-06 H). MIT.
- **Raw ANSI escape codes, no TUI framework.** A wall display needs: hide
  cursor, clear screen, draw text, color. That's ~50 lines, no dependency.
  (blessed/termui add weight + fragility for zero benefit.)
- **Block-digit countdown** (airport-departure-board style) — font-size
  independent, enormous at any terminal resolution. Solves the font problem.
- **Config file** `~/.config/prayer-times/config.toml` (lat, lon, timezone,
  method, madhab) — user deploys it later; the binary uses defaults (Elk
  Grove/ISNA/America_Los_Angeles) when absent.
- **Test oracle = the JS web app's verified reference values** (Elk Grove
  2026-08-09: Fajr 4:53 AM, Dhuhr 1:12 PM, Asr 4:59 PM, Maghrib 8:07 PM,
  Isha 9:28 PM; DST spring/fall behavior). If Go matches JS within 1 minute,
  the port is correct.
- **Deploy = single static binary** + systemd. `GOOS=linux GOARCH=arm64
  go build`. No interpreter, no deps on the Pi.

## Task List

### Phase 1: Foundation

- [ ] **Task 1: Go module + adhango + go-hijri**
  - `go mod init`, add `adhango`, `go-hijri`, `github.com/...` TOML lib
  - Smoke test: compute Elk Grove times in a Go test, compare to JS reference
    values (within 1 min)
  - **Checkpoint:** Go test passes with adhango times matching the web app

- [ ] **Task 2: Config loading**
  - `config.toml` (lat, lon, timezone, method, madhab) with defaults fallback
  - Test: default when missing, override when present

### Phase 2: Core Features

- [ ] **Task 3: Prayer-time core (ports of our lib logic)**
  - `getNextPrayer`, `getNextPrayerTime` (tomorrow-Fajr rollover),
    `getDailySchedule`, `formatTime` — same behavior as `src/lib/prayer-times.ts`
  - Tests: post-Isha → tomorrow Fajr; DST; method differences (Umm al-Qura
    earlier Fajr)

- [ ] **Task 4: Hijri date**
  - `getHijriDate` via `go-hijri` Umm al-Qura — label "Safar 26, 1448 AH"
  - Test against the known JS value

### Phase 3: TUI Rendering

- [ ] **Task 5: ANSI renderer**
  - Clear screen, hide cursor, color, positioning primitives
  - Block-digit font (digits 0-9 as 3×5 or 5×7 char grids)
  - Test: digit rendering is deterministic (golden output)

- [ ] **Task 6: Countdown panel**
  - Big block-digit countdown (HH:MM:SS) + prayer name + time
  - Date header (Gregorian + Hijri)
  - Test: renders correct strings for a fixed now

- [ ] **Task 7: Schedule panel**
  - Five prayers with times, next highlighted
  - Test: renders correct rows

### Phase 4: App Loop + Deploy

- [ ] **Task 8: Main loop + screen switching**
  - 1s tick, panel rotation (countdown ↔ schedule), keyboard escape

- [ ] **Task 9: Pi deploy (systemd + binary)**
  - Cross-compile arm64, `deploy/kiosk.service` (runs on tty1, Restart=always)
  - Install script

### Checkpoint: Complete
- [ ] All tests pass (Go unit tests)
- [ ] Cross-compiled binary runs on the Pi, displays countdown on tty1
- [ ] Config file honored (deployed later by user)
- [ ] Human review before final install

## Risks and Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| adhango API differs from JS (names/units) | Med | Smoke test Task 1 compares outputs; reference values are the oracle |
| go-hijri Umm al-Qura vs Intl drift | Low | Test against known dates; fallback to arithmetic Hijri if off |
| Block digits look bad on 800×480 | Med | Prototype in Task 5; adjust cell size (3×5 vs 5×7) early |
| tty1 font too small for text | Med | `setfont` Terminus at boot (in install script); block digits are size-independent |
| TOML lib choice | Low | `github.com/BurntSushi/toml` — standard, MIT |

## Open Questions

- [ ] Which TOML library? (default: BurntSushi/toml)
- [ ] Panel rotation timing (e.g. 30s countdown / 15s schedule)?
- [ ] Config file location preference (`/etc/prayer-times/config.toml` vs
      `~/.config/...`)?

## Parallelization

Sequential — each task builds on the previous. Tasks 1-2 (foundation) and
3-4 (core) can be reviewed together. Tasks 5-8 (TUI) are the largest chunk;
Task 5 (renderer) is the riskiest visually — do it early.
