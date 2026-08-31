# Task List: Prayer Times Wall Display

Plan: `tasks/plan.md` · Spec: `docs/spec.md`

---

## Task 1: Install deps + verify `adhan` API on web

**Description:** Run `pnpm install` to materialize `node_modules`. Then verify the `adhan` v4.4.4 API surface (PrayerTimes, currentPrayer/nextPrayer/timeForPrayer, CalculationMethod, and especially the Hijri Calendar) actually works in a Node/web context. Resolve Open Question #1 (Hijri) and #2 (test framework) here so later tasks don't build on guesswork.

**Acceptance criteria:**
- [ ] `pnpm install` completes; `node_modules/adhan` exists
- [ ] A script using `Coordinates`/`CalculationMethod`/`PrayerTimes` computes times for Elk Grove without error
- [ ] Hijri date API confirmed (either `adhan` Calendar or `Intl` islamic fallback) — Open Question #1 closed
- [ ] Test framework decision made (Vitest vs Jest) — Open Question #2 closed

**Verification:**
- [ ] `pnpm exec tsc --noEmit` passes on a scratch script
- [ ] Scratch script prints correct-looking times for Elk Grove

**Dependencies:** None

**Files likely touched:** `package.json` (maybe test deps), scratch verification script (removed after)

**Estimated scope:** Small

---

## Task 2: `src/lib/prayer-times.ts` — adhan wrapper

**Description:** Isolate all `adhan` usage behind a small typed module. Export functions to get today's `PrayerTimes`, the next prayer, and formatted time strings. Always format with explicit `America/Los_Angeles` timezone. Accept settings (coordinates + method) so Task 8 can drive it.

**Acceptance criteria:**
- [ ] `getTodayTimes(settings)` returns a `PrayerTimes` for today's date
- [ ] `getNextPrayer(times)` / `getNextPrayerTime(times)` work
- [ ] `formatTime(date)` always uses `America/Los_Angeles` (never device-local)
- [ ] No `adhan` import outside this module

**Verification:**
- [ ] Unit tests pass (with Task 5 framework)
- [ ] `pnpm exec tsc --noEmit` clean

**Dependencies:** Task 1

**Files likely touched:** `src/lib/prayer-times.ts`, `tests/lib/prayer-times.test.ts` (later)

**Estimated scope:** Small

---

## Task 3: `src/lib/settings.ts` — settings state + persistence

**Description:** Define the settings shape (location: lat/lon/tz, calculation method key, madhab) with sensible defaults (Elk Grove + North America). Load from `localStorage` on init, save on change, expose a React hook or store so screens react to changes. Handle corrupt/missing storage gracefully.

**Acceptance criteria:**
- [ ] Defaults: Elk Grove (38.4088, -121.3716), `America/Los_Angeles`, NorthAmerica (ISNA) method
- [ ] Loads from `localStorage`; falls back to defaults on missing/corrupt data
- [ ] Save persists settings; reload restores them
- [ ] React hook/API to read + update settings

**Verification:**
- [ ] Unit tests for load/save/fallback
- [ ] Manual: change setting, reload, setting persists

**Dependencies:** Task 1 (storage available on web)

**Files likely touched:** `src/lib/settings.ts`, `tests/lib/settings.test.ts`

**Estimated scope:** Small

---

## Task 4: `src/lib/hijri.ts` — Hijri date conversion helper

**Description:** Wrap the confirmed Hijri mechanism from Task 1 into a typed helper returning the current Hijri date (day, month name, year). If `adhan` ships a Calendar, use it; otherwise `Intl.DateTimeFormat('en-US-u-ca-islamic')`.

**Acceptance criteria:**
- [ ] Returns current Hijri date (day, month, year) correctly
- [ ] Month names render in English (e.g. "Ramadan 10, 1447")
- [ ] Unit-testable pure function

**Verification:**
- [ ] Unit tests pass
- [ ] Cross-check against a known Hijri date

**Dependencies:** Task 1

**Files likely touched:** `src/lib/hijri.ts`, `tests/lib/hijri.test.ts`

**Estimated scope:** Small

---

## Task 5: Test setup + unit tests for `src/lib/`

**Description:** Stand up the test framework decided in Task 1 (Vitest or Jest-with-Expo-preset). Write unit tests covering the pure logic in `src/lib/` (prayer-times, settings, hijri). ≥80% coverage on `src/lib/`. Use a known-good Elk Grove reference time for regression anchoring.

**Acceptance criteria:**
- [ ] Test runner works via `pnpm test`
- [ ] `src/lib/` coverage ≥80%
- [ ] At least one reference-time test anchored to a known-good Elk Grove value
- [ ] Tests are deterministic (no time-dependent flakes)

**Verification:**
- [ ] `pnpm test` green
- [ ] `pnpm exec tsc --noEmit` clean

**Dependencies:** Tasks 2, 3, 4

**Files likely touched:** `package.json`, `vitest.config.ts` (or jest config), `tests/**`

**Estimated scope:** Medium (3-5 files)

---

## Checkpoint: Foundation
- [ ] `pnpm test` green, `pnpm exec tsc --noEmit` clean
- [ ] `pnpm exec expo export --platform web` builds
- [ ] Review with human before Phase 2

---

## Task 6: Countdown panel (index)

**Description:** Build the default Panel 1. Big countdown (HH:MM:SS) to next prayer, next prayer name, next prayer's time in a corner. Tick every second. Use `src/lib/prayer-times.ts`. Handle "between Isha and Fajr" (next is tomorrow's Fajr).

**Acceptance criteria:**
- [ ] Shows next prayer name (e.g. "Maghrib")
- [ ] Countdown updates every second
- [ ] Next prayer time shown in a corner
- [ ] Correctly shows tomorrow's Fajr after Isha
- [ ] Dark, high-contrast styling (Task 11 refines)

**Verification:**
- [ ] Manual: run `pnpm web`, observe countdown ticking
- [ ] Unit test for next-prayer computation logic

**Dependencies:** Tasks 2, 3, 5

**Files likely touched:** `src/app/index.tsx`, `src/components/Countdown.tsx`, `tests/`

**Estimated scope:** Medium

---

## Task 7: Schedule panel (schedule)

**Description:** Build Panel 2: today's five daily prayers (Fajr, Dhuhr, Asr, Maghrib, Isha) with times, computed for today from settings. Highlight the next/current prayer subtly.

**Acceptance criteria:**
- [ ] All five prayers listed with correct times
- [ ] Next prayer subtly highlighted
- [ ] Dark, high-contrast styling

**Verification:**
- [ ] Manual: observe five correct times for Elk Grove
- [ ] Data comes from `src/lib/prayer-times.ts` (no adhan import)

**Dependencies:** Tasks 2, 3, 5

**Files likely touched:** `src/app/schedule.tsx`, `src/components/PrayerList.tsx`

**Estimated scope:** Small-Medium

---

## Task 8: Settings panel (settings)

**Description:** Build Panel 3: user-configurable calculation method (all `adhan` methods) and location (latitude/longitude, timezone). Persist via `src/lib/settings.ts`. Changes reflect on other panels immediately. Inputs validated.

**Acceptance criteria:**
- [ ] Dropdown/selector for calculation method (all `adhan` methods)
- [ ] Inputs for latitude, longitude, timezone
- [ ] Validation: lat [-90,90], lon [-180,180], tz valid IANA name
- [ ] Changes persist to `localStorage` and reflect on Panels 1 & 2 immediately
- [ ] Dark, high-contrast styling

**Verification:**
- [ ] Manual: change method, verify countdown/schedule update
- [ ] Unit tests for validation logic

**Dependencies:** Tasks 2, 3, 5

**Files likely touched:** `src/app/settings.tsx`, `src/components/`

**Estimated scope:** Medium

---

## Task 9: Date/time header (Gregorian + Hijri)

**Description:** Build the header shown on panels (or at least Panel 1): current date/time in Gregorian and Hijri, updating live (minute-level). Uses `src/lib/hijri.ts`.

**Acceptance criteria:**
- [ ] Shows Gregorian date + time
- [ ] Shows Hijri date (e.g. "Ramadan 10, 1447 AH")
- [ ] Updates at least every minute
- [ ] Dark, high-contrast styling

**Verification:**
- [ ] Manual: observe both dates update
- [ ] Hijri value from `src/lib/hijri.ts`

**Dependencies:** Tasks 4, 6 (or standalone component used by panels)

**Files likely touched:** `src/components/DateHeader.tsx`, panel layouts

**Estimated scope:** Small

---

## Task 10: Swipeable navigation shell

**Description:** Wrap the three panels in swipeable horizontal navigation via `react-native-gesture-handler`. Test web swipe/drag; if unreliable, fall back to CSS `overflow-x: scroll` (Open Question #3). Keep the existing tab bar or replace with a minimal pager indicator.

**Acceptance criteria:**
- [ ] Swipe/drag between the three panels works on web
- [ ] Panel order: Countdown → Schedule → Settings
- [ ] A visible indicator of which panel you're on
- [ ] Works with touch (touchscreen Pi) and mouse drag

**Verification:**
- [ ] Manual: swipe through all three panels in `pnpm web`
- [ ] Confirm gesture-handler web impl or apply fallback

**Dependencies:** Tasks 6, 7, 8

**Files likely touched:** `src/app/_layout.tsx`, `src/components/app-tabs.tsx`, new pager component

**Estimated scope:** Medium (may be the riskiest task)

---

## Checkpoint: Core Features
- [ ] All three panels work end-to-end, swipeable
- [ ] Times correct for Elk Grove; settings changes propagate
- [ ] Review with human before Phase 3

---

## Task 11: Dark high-contrast theme

**Description:** Establish the dark theme as a shared design system: near-black background, white/near-white text, high contrast, large type for glanceability. Apply consistently across all panels. Make it the default (no light mode needed initially).

**Acceptance criteria:**
- [ ] Single theme constants file (colors, spacing, type scale)
- [ ] All panels use theme; no hardcoded colors scattered
- [ ] Contrast ratio ≥ 7:1 for body text (WCAG AAA)
- [ ] Readable from across the room (large type, high contrast)

**Verification:**
- [ ] Manual: view on a large screen from distance
- [ ] Contrast check on key text pairs

**Dependencies:** Tasks 6, 7, 8, 9

**Files likely touched:** `src/theme.ts` (or `src/lib/theme.ts`), all components

**Estimated scope:** Medium

---

## Task 12: Countdown rollover + DST correctness

**Description:** Verify and fix edge cases: countdown rolls over correctly at midnight (Isha → next-day Fajr), and prayer times stay correct across DST transitions (formatting always with `America/Los_Angeles`). Add tests for the rollover computation.

**Acceptance criteria:**
- [ ] Countdown rolls to tomorrow's Fajr after Isha passes
- [ ] No negative or stale countdown values
- [ ] DST transition times computed correctly (test with a known DST date)
- [ ] All times formatted with explicit tz

**Verification:**
- [ ] Unit tests for rollover + DST cases
- [ ] Manual: compare against a known source around a DST boundary

**Dependencies:** Tasks 6, 7

**Files likely touched:** `src/lib/prayer-times.ts`, `tests/`

**Estimated scope:** Small-Medium

---

## Task 13: Kiosk build + serve test

**Description:** Produce the static web export and verify it serves correctly as a kiosk page: no server dependency, works offline, loads fast. Optionally test in the Pi's browser (or Chromium kiosk mode). Document the kiosk run command for the Pi.

**Acceptance criteria:**
- [ ] `pnpm exec expo export --platform web` succeeds
- [ ] Static export serves via a simple static server (e.g. `python -m http.server`) and renders
- [ ] Works with network disabled (all calculation client-side)
- [ ] Documented kiosk run instructions (e.g. Chromium `--kiosk`)

**Verification:**
- [ ] Manual: serve the export, load in browser, verify panels work
- [ ] Disconnect network, reload, still works

**Dependencies:** Tasks 6-12

**Files likely touched:** `README.md` (kiosk instructions), maybe `app.json`

**Estimated scope:** Small

---

## Checkpoint: Complete
- [ ] All spec success criteria met
- [ ] `pnpm test` green, lint clean, type-check clean
- [ ] Ready for code review (code-review-and-quality skill)

---

## Definition of Done (project-wide)
- [ ] Tests pass, no regressions
- [ ] Behavior verified at runtime (kiosk build renders)
- [ ] Docs updated (README, spec, intent)
- [ ] Clean commit history (git-workflow-and-versioning)
