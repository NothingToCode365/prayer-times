# Implementation Plan: Prayer Times Wall Display

## Overview

Build a swipeable, always-on prayer-times wall display as an Expo (SDK 57) web app. Three panels: Countdown (next prayer + countdown), Schedule (today's five prayers), Settings (configurable calculation method + location). All calculation client-side via `adhan` v4.4.4; dark high-contrast theme; kiosk-ready static web export for a Raspberry Pi wall display. Explicit `America/Los_Angeles` timezone for all times.

## Architecture Decisions

1. **All calculation in `src/lib/`** — components never import `adhan` directly. Isolates the calculation-critical path, makes it unit-testable, and keeps screens dumb.
2. **`adhan` for prayer times + Hijri date** — single library, no extra dependency (verify Hijri API during Task 1).
3. **Settings via `localStorage`** — no backend, survives reload, works offline.
4. **Swipeable panels via `react-native-gesture-handler`** — already a dependency; web-supported. Fallback to CSS `overflow-x: scroll` if the web gesture impl is unreliable (Open Question #3).
5. **Explicit timezone everywhere** — prayer times are UTC `Date`s; always format with `America/Los_Angeles`, never device-local implicit.
6. **Static web export for kiosk** — `expo export --platform web` produces the served bundle; no server, no auth.

## Task List

### Phase 1: Foundation
- [ ] **Task 1:** Install deps + verify `adhan` API (Hijri calendar) on web
- [ ] **Task 2:** `src/lib/prayer-times.ts` — adhan wrapper (today's times, next prayer, formatting)
- [ ] **Task 3:** `src/lib/settings.ts` — settings state + localStorage persistence
- [ ] **Task 4:** `src/lib/hijri.ts` — Hijri date conversion helper
- [ ] **Task 5:** Test setup (Vitest or Jest) + unit tests for `src/lib/`

### Checkpoint: Foundation
- [ ] Tests pass, type-check clean, `expo export --platform web` builds

### Phase 2: Core Features
- [ ] **Task 6:** Countdown panel (index) — big countdown, next prayer name, next time corner
- [ ] **Task 7:** Schedule panel (schedule) — today's five prayers with times
- [ ] **Task 8:** Settings panel (settings) — calculation method + location, persisted
- [ ] **Task 9:** Date/time header — Gregorian + Hijri, live update
- [ ] **Task 10:** Swipeable navigation shell — 3 panels, gesture + web fallback

### Checkpoint: Core Features
- [ ] All three panels work end-to-end, swipeable, times correct for Elk Grove
- [ ] Review with human before proceeding

### Phase 3: Polish
- [ ] **Task 11:** Dark high-contrast theme — default dark, readable from across the room
- [ ] **Task 12:** Countdown rollover at midnight + DST correctness verification
- [ ] **Task 13:** Kiosk build + serve test (`expo export --platform web`, static serve, offline check)

### Checkpoint: Complete
- [ ] All spec success criteria met
- [ ] Ready for code review (code-review-and-quality)

## Risks and Mitigations

| Risk | Impact | Mitigation |
|------|--------|------------|
| `adhan` Hijri calendar API unknown | Med | Verify in Task 1; fallback to `Intl.DateTimeFormat` with `islamic` calendar (Open Question #1) |
| `react-native-gesture-handler` web swipe unreliable | Med | Verify in Task 10; fallback to CSS `overflow-x: scroll` (Open Question #3) |
| Test framework install issues with Expo SDK 57 | Low | Try Vitest first, fallback Jest preset (Open Question #2) |
| DST/timezone bugs | Med | Explicit `America/Los_Angeles` in all formatting; Task 12 verifies DST transitions |
| Kiosk browser compatibility (older Pi webview) | Low | Test with the actual Pi browser during Task 13 |

## Open Questions

1. **Hijri calendar API:** Does `adhan` v4.4.4 ship a Hijri date conversion usable on web, or do we need `Intl`/helper?
2. **Test framework:** Vitest vs. Jest-with-Expo-preset for SDK 57.
3. **Swipe on web:** Confirm gesture-handler web swipe works, or use CSS fallback.
