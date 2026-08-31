# Spec: Prayer Times Wall Display

## Objective

An always-on, wall-mounted prayer times display for the household. Runs as a kiosk web app on a Raspberry Pi with an attached screen, flush-mounted in drywall. Users glance at it from across the room — no keyboard, no mouse, minimal interaction. It shows the countdown to the next prayer, the five daily prayer times, and the current date/time in both Gregorian and Hijri calendars. Dark, high-contrast theme for readability at a glance and for nighttime use.

**User:** The household (includes elderly family members). Read-only consumers; nobody operates the device directly.

**Success:** Times are correct for Elk Grove, CA (via `adhan`), legible from across the room, dark and high-contrast, night-friendly, and run as a kiosk browser on a Pi (Linux) without native app packaging.

## Tech Stack

| Layer | Choice | Version | Notes |
|-------|--------|---------|-------|
| Framework | Expo (React Native + expo-router) | SDK 57 (`expo` ~57.0.4) | Already scaffolded; web output is the kiosk target |
| UI | React Native (react-native-web) | RN 0.86.0 / rn-web ~0.21.0 | Cross-platform components render on web |
| Routing | expo-router | ~57.0.4 | File-based; existing tabs layout (app-tabs.tsx) |
| Prayer calc | `adhan` | ^4.4.4 | Pure client-side; no network |
| Swiping | `react-native-gesture-handler` | ~2.32.0 | Already a dependency; web-supported |
| Hijri date | `adhan`'s built-in Hijri calendar | (verify API) | **Open Question #1** |
| Timezone formatting | Native `Intl` / `Temporal` | — | Prayer times are UTC; MUST format with explicit `America/Los_Angeles` |
| Persistence | `localStorage` (web) | — | Settings survive reload; no backend |

## Commands

```bash
# Install dependencies (pnpm workspace)
pnpm install

# Start Expo dev server (web target for kiosk preview)
pnpm web          # = expo start --web

# Lint
pnpm lint         # = expo lint

# Type-check
pnpm exec tsc --noEmit

# Build static web output (for kiosk serving)
pnpm exec expo export --platform web

# Test (when test framework is added — see Testing Strategy)
pnpm test
```

## Project Structure

```
src/
  app/                    → expo-router routes (file-based)
    _layout.tsx           → root layout (renders AppTabs)
    index.tsx             → Panel 1: Countdown / Next Prayer (default)
    schedule.tsx          → Panel 2: Today's five daily prayers
    settings.tsx          → Panel 3: Calculation method + settings
  components/
    app-tabs.tsx          → swipeable tab bar (existing)
    Countdown.tsx         → big countdown + next prayer name
    PrayerList.tsx        → today's five times
    DateHeader.tsx        → Gregorian + Hijri date/time
  lib/
    prayer-times.ts       → adhan wrapper (compute today's PrayerTimes)
    settings.ts           → settings state + localStorage persistence
    hijri.ts              → Hijri date conversion helper
tests/                    → unit tests (see Testing Strategy)
docs/
  intent/                 → confirmed intent from interview-me
  spec.md                 → this document
tasks/
  plan.md                 → implementation plan (Phase 2)
  todo.md                 → task list (Phase 3)
```

## Code Style

- TypeScript strict; no `any` except where unavoidable (and then justified).
- Functional components + hooks; no class components.
- Import path alias `@/` → `src/` (already configured).
- All prayer-time logic isolated in `src/lib/` — components never import `adhan` directly.
- Format prayer times with explicit timezone, never device-local implicit.

```tsx
// src/lib/prayer-times.ts — example
import { Coordinates, CalculationMethod, PrayerTimes } from "adhan";

const ELK_GROVE = { lat: 38.4088, lon: -121.3716, tz: "America/Los_Angeles" };

export function getTodayTimes(): PrayerTimes {
  return new PrayerTimes(
    new Coordinates(ELK_GROVE.lat, ELK_GROVE.lon),
    new Date(),
    CalculationMethod.NorthAmerica()
  );
}

// Format: always explicit timezone
export function formatTime(date: Date, tz: string): string {
  return new Intl.DateTimeFormat("en-US", {
    hour: "numeric", minute: "2-digit", timeZone: tz,
  }).format(date);
}
```

## Testing Strategy

- **Framework:** Vitest (or Jest via Expo preset) — decide at implementation (**Open Question #2**).
- **Location:** `tests/` at repo root, mirroring `src/` structure.
- **Focus:** Pure logic — `src/lib/` (prayer-times, hijri, settings). UI components get light rendering tests; full UI coverage is not a goal for a kiosk.
- **Coverage target:** ≥80% on `src/lib/` (the calculation-critical path).
- **Test data:** Known-good prayer times for Elk Grove from a reference source, to catch regressions in calculation.

## Boundaries

**Always do:**
- Run `pnpm lint` and `pnpm exec tsc --noEmit` before commits
- Format prayer times with explicit timezone (`America/Los_Angeles`)
- Use the isolated `src/lib/` layer for all calculation/settings logic
- Validate settings inputs (latitude, longitude, method)

**Ask first:**
- Adding a dependency (especially non-Expo)
- Changing the routing structure (new routes, tab changes)
- Changing the calculation method defaults
- Changing the config / kiosk serving setup

**Never do:**
- Commit secrets or credentials
- Edit vendor directories
- Remove failing tests without approval
- Hardcode timezone assumptions — always explicit

## Success Criteria

1. **Countdown panel (index):** Shows next prayer name, countdown (HH:MM:SS) to its time, and the next prayer's time in a corner. Countdown updates at least every second and rolls over correctly at midnight.
2. **Schedule panel (schedule):** Shows all five daily prayers (Fajr, Dhuhr, Asr, Maghrib, Isha) with times, computed for today, correct for Elk Grove, CA.
3. **Settings panel (settings):** Lets the user set the calculation method (from `adhan`'s supported methods) and the location (latitude/longitude), based on their preference. Defaults: Elk Grove coordinates + North America (ISNA) method. Persists to `localStorage`; changes reflect on all other panels immediately.
4. **Date/time header:** Shows current date and time in **both Gregorian and Hijri** calendars, updating live.
5. **Carousel navigation:** The three panels are arranged in a horizontal carousel with **indicator dots at the bottom** to navigate (and show position). No tab bar. Works on web (click dots / drag) and touch.
6. **Dark, high-contrast theme:** Default theme is dark with high contrast (white/near-white text on near-black background). Readable from across the room at arm's length on a wall-mounted screen.
7. **4:3 aspect ratio:** Target the kiosk display at 4:3 (e.g. 1024×768). Layout must look correct in a 4:3 viewport.
8. **Kiosk-ready:** `pnpm exec expo export --platform web` produces a static build that serves as a kiosk page (no server, no auth, no backend).
9. **Timezone correctness:** All displayed prayer times formatted with the configured IANA timezone, verified correct under DST transitions.
10. **Offline:** Once loaded, the app renders correct times with no network access (no API calls at runtime).
11. **Timezone picker:** Settings offers a predefined list of IANA timezone identifiers (from `Intl.supportedValuesOf('timeZone')`, the same tz database as Wikipedia's list), so the user never types a raw tz string.
12. **GPS location:** Settings offers a "Use Current Location" button that reads geolocation (browser `navigator.geolocation`) and populates latitude/longitude (+ best-effort timezone).

## Open Questions

1. **Hijri calendar API:** Does `adhan` v4.4.4 ship a Hijri date conversion (`Calendar` class) usable on web, or do we need `Intl.DateTimeFormat` with `islamic` calendar / a small helper? Verify during implementation.
2. **Test framework:** Vitest vs. Jest-with-Expo-preset for SDK 57 — pick whichever installs cleanly with the existing pnpm setup.
3. **Swipe on web:** Confirm `react-native-gesture-handler`'s web implementation of horizontal swipe/drag works for the panels, or whether a CSS `overflow-x: scroll` fallback is needed for the kiosk browser.
