import {
  Coordinates,
  PrayerTimes,
  type CalculationParameters,
} from "adhan";
import {
  CALCULATION_METHODS,
  MADHABS,
  type PrayerSettings,
} from "./settings-types";

/** The five daily prayers, in order. Sunrise is intentionally excluded. */
export const DAILY_PRAYERS = [
  "fajr",
  "dhuhr",
  "asr",
  "maghrib",
  "isha",
] as const;

export type DailyPrayer = (typeof DAILY_PRAYERS)[number];

/** Human-readable labels for each prayer. */
export const PRAYER_LABELS: Record<DailyPrayer, string> = {
  fajr: "Fajr",
  dhuhr: "Dhuhr",
  asr: "Asr",
  maghrib: "Maghrib",
  isha: "Isha",
};

/** Build adhan CalculationParameters from user settings. */
export function getCalculationParams(settings: PrayerSettings): CalculationParameters {
  const method = CALCULATION_METHODS[settings.method];
  if (!method) {
    throw new Error(`Unknown calculation method: ${settings.method}`);
  }
  const params = method.params();
  const madhab = MADHABS[settings.madhab];
  if (madhab) {
    params.madhab = madhab.value as never;
  }
  return params;
}

/** Compute prayer times for a given date (defaults to today) from settings. */
export function getTimes(
  settings: PrayerSettings,
  date: Date = new Date(),
): PrayerTimes {
  const coords = new Coordinates(settings.latitude, settings.longitude);
  const params = getCalculationParams(settings);
  return new PrayerTimes(coords, date, params);
}

/**
 * The prayer that is next, accounting for the post-Isha → tomorrow-Fajr gap.
 * adhan's nextPrayer() returns "none" after Isha (no prayer until tomorrow),
 * so we map that to tomorrow's Fajr.
 */
export function getNextPrayer(
  times: PrayerTimes,
  now: Date = new Date(),
): DailyPrayer {
  const next = times.nextPrayer(now);
  if (next === "none") return "fajr"; // after Isha → next is tomorrow's Fajr
  if (next === "sunrise") return "fajr"; // defensive: never surface sunrise as "next"
  return next as DailyPrayer;
}

/** Date of the next occurrence of a given prayer (handles tomorrow-Fajr). */
export function getNextPrayerTime(
  settings: PrayerSettings,
  times: PrayerTimes,
  now: Date = new Date(),
): Date {
  const next = getNextPrayer(times, now);
  const todayTime = times.timeForPrayer(next);
  // If today's time already passed (or is null), it's tomorrow's.
  if (!todayTime || todayTime.getTime() <= now.getTime()) {
    const tomorrow = new Date(now);
    tomorrow.setDate(tomorrow.getDate() + 1);
    const t = getTimes(settings, tomorrow).timeForPrayer(next);
    if (t) return t;
  }
  return todayTime ?? now; // fallback: now (shouldn't happen outside polar circles)
}

/**
 * Format a prayer time as a locale time string, ALWAYS in the settings timezone.
 * adhan returns absolute UTC Dates; formatting without an explicit timezone
 * would silently use the device clock, which a kiosk must never trust.
 */
export function formatTime(date: Date, timezone: string): string {
  return new Intl.DateTimeFormat("en-US", {
    hour: "numeric",
    minute: "2-digit",
    timeZone: timezone,
  }).format(date);
}

/** Map a PrayerTimes instance to a list of { prayer, time } for today. */
export function getDailySchedule(
  settings: PrayerSettings,
  date: Date = new Date(),
): { prayer: DailyPrayer; time: Date }[] {
  const times = getTimes(settings, date);
  return DAILY_PRAYERS.flatMap((prayer) => {
    const time = times.timeForPrayer(prayer);
    return time ? [{ prayer, time }] : [];
  });
}
