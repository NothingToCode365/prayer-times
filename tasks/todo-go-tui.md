# Task List: Prayer-times Go TUI

Each task has acceptance criteria + verification. Dependencies listed per task.

## Phase 1: Foundation

### Task 1: Go module + adhango + go-hijri
**Description:** Initialize the Go module, add the `adhango` (official Go
adhan port) and `go-hijri` (Umm al-Qura) libraries, and prove the math matches
the JS web app's verified output with a smoke test.

**Acceptance criteria:**
- [ ] `go.mod` exists with adhango + go-hijri
- [ ] Elk Grove (38.4088, -121.3716, ISNA/Shafi, America/Los_Angeles)
      2026-08-09 times match the JS reference within 1 minute:
      Fajr 4:53 AM, Dhuhr 1:12 PM, Asr 4:59 PM, Maghrib 8:07 PM, Isha 9:28 PM
- [ ] `go test ./...` passes

**Verification:**
- [ ] `go test ./...`
- [ ] Smoke test output shows all 5 times matching reference

**Dependencies:** None

**Files likely touched:**
- `go.mod`, `go.sum`
- `internal/prayer/prayer_test.go` (smoke test)

**Estimated scope:** Small

---

### Task 2: Config loading
**Description:** Load a `config.toml` (latitude, longitude, timezone,
calculation method, madhab) with defaults when the file is absent or invalid.

**Acceptance criteria:**
- [ ] Missing file → defaults (Elk Grove / ISNA / Shafi / America/Los_Angeles)
- [ ] Present file → overrides applied
- [ ] Invalid file → defaults + logged warning (never crash)

**Verification:**
- [ ] `go test ./...`
- [ ] Unit tests: missing / present / corrupt config

**Dependencies:** Task 1

**Files likely touched:**
- `internal/config/config.go`, `internal/config/config_test.go`
- `config.example.toml`

**Estimated scope:** Small

---

## Phase 2: Core Features

### Task 3: Prayer-time core
**Description:** Port the verified logic from `src/lib/prayer-times.ts`:
getNextPrayer (post-Isha → tomorrow Fajr), getNextPrayerTime, getDailySchedule,
formatTime. Same behavior, Go implementation.

**Acceptance criteria:**
- [ ] Post-Isha at 11 PM → next is tomorrow's Fajr (~4:54 AM)
- [ ] DST spring-forward (Mar 8 2026) Fajr jumps ~1h (5:16 → 6:15 AM)
- [ ] Umm al-Qura Fajr earlier than ISNA (larger angle)
- [ ] formatTime always uses config timezone (never device-local)

**Verification:**
- [ ] `go test ./...`
- [ ] Tests mirror the JS test suite (same dates/expected values)

**Dependencies:** Tasks 1, 2

**Files likely touched:**
- `internal/prayer/prayer.go`, `internal/prayer/prayer_test.go`

**Estimated scope:** Medium

---

### Task 4: Hijri date
**Description:** `getHijriDate` via go-hijri Umm al-Qura — returns
day/month/year/label matching the JS `Intl` output.

**Acceptance criteria:**
- [ ] 2026-08-09 → "Safar 26, 1448 AH" (matches JS known value)
- [ ] Day range 1-30, valid month/year

**Verification:**
- [ ] `go test ./...`
- [ ] Hijri test with known date

**Dependencies:** Task 1

**Files likely touched:**
- `internal/prayer/hijri.go`, `internal/prayer/hijri_test.go`

**Estimated scope:** Small

---

## Phase 3: TUI Rendering

### Task 5: ANSI renderer
**Description:** Terminal rendering primitives (clear, hide cursor, color,
positioning) + the block-digit font for huge size-independent digits.

**Acceptance criteria:**
- [ ] Clear screen + hide cursor work (escape sequences)
- [ ] Block digits 0-9 render as deterministic character grids
- [ ] Colors applied via ANSI codes (dark theme: near-black bg, light text,
      accent highlight)

**Verification:**
- [ ] `go test ./...`
- [ ] Golden test: digit '0' renders exact expected string

**Dependencies:** Task 3 (uses times in later tasks, but renderer is standalone)

**Files likely touched:**
- `internal/ui/ansi.go`, `internal/ui/digits.go`, tests

**Estimated scope:** Medium

---

### Task 6: Countdown panel
**Description:** The primary glance view — big block-digit countdown
(HH:MM:SS), next prayer name, its time, Gregorian + Hijri date header.

**Acceptance criteria:**
- [ ] For a fixed "now", renders the correct countdown + prayer name + time
- [ ] Date header shows Gregorian weekday/date + Hijri label

**Verification:**
- [ ] `go test ./...`
- [ ] Render test: fixed now → exact expected string
- [ ] Manual: run on dev machine, visually verify layout

**Dependencies:** Tasks 3, 4, 5

**Files likely touched:**
- `internal/ui/countdown_panel.go`, test

**Estimated scope:** Medium

---

### Task 7: Schedule panel
**Description:** Five prayers with times, next prayer highlighted.

**Acceptance criteria:**
- [ ] Renders all 5 prayers with formatted times
- [ ] Next prayer visually distinct (accent color)

**Verification:**
- [ ] `go test ./...`
- [ ] Render test for a fixed now

**Dependencies:** Tasks 3, 5

**Files likely touched:**
- `internal/ui/schedule_panel.go`, test

**Estimated scope:** Small

---

## Phase 4: App Loop + Deploy

### Task 8: Main loop + screen switching
**Description:** 1s tick driving the countdown; panel rotation (countdown ↔
schedule); graceful exit (Ctrl+C / 'q').

**Acceptance criteria:**
- [ ] Countdown ticks each second
- [ ] Panels rotate on a timer (defaults configurable)
- [ ] Ctrl+C / 'q' exits cleanly (restores cursor, clears screen)

**Verification:**
- [ ] `go test ./...` (loop logic testable with injected ticker)
- [ ] Manual: run on dev machine, watch countdown tick + panels rotate

**Dependencies:** Tasks 6, 7

**Files likely touched:**
- `cmd/prayer-times/main.go`
- `internal/app/app.go`, test

**Estimated scope:** Medium

---

### Task 9: Pi deploy (systemd + binary)
**Description:** Cross-compile arm64 binary, systemd unit that runs the kiosk
on tty1 with crash recovery, install script.

**Acceptance criteria:**
- [ ] `GOOS=linux GOARCH=arm64 go build` produces a working binary
- [ ] systemd unit: runs on tty1, Restart=always
- [ ] Install script copies binary + unit, enables service
- [ ] Fix the earlier `StartLimitIntervalSec` location (moves to `[Unit]`)

**Verification:**
- [ ] Cross-compile succeeds
- [ ] Binary runs on the Pi (or a Linux box) and renders countdown
- [ ] `systemctl start prayer-times` brings it up on tty1

**Dependencies:** Task 8

**Files likely touched:**
- `deploy/kiosk.service`, `deploy/install-tui.sh`
- `Makefile` (build targets: amd64, arm64)

**Estimated scope:** Medium

---

## Checkpoint: Complete
- [ ] All Go unit tests pass
- [ ] Cross-compiled binary renders countdown + schedule on the Pi tty1
- [ ] Config file honored (user deploys config later)
- [ ] Human review before final install
