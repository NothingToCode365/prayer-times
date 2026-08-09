import { useEffect, useMemo, useState } from "react";
import {
  getNextPrayer,
  getNextPrayerTime,
  getTimes,
  PRAYER_LABELS,
} from "../lib/prayer-times";
import { useSettings } from "../lib/settings";

export interface CountdownState {
  /** Name of the next prayer, e.g. "Maghrib" */
  prayerName: string;
  /** Time of the next prayer (Date) */
  prayerTime: Date;
  /** Milliseconds remaining until the next prayer */
  remainingMs: number;
  /** Formatted countdown "HH:MM:SS" */
  hhmmss: string;
}

/** Format a duration in ms as "HH:MM:SS" (clamped at 0). */
export function formatCountdown(ms: number): string {
  const totalSeconds = Math.max(0, Math.floor(ms / 1000));
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  const seconds = totalSeconds % 60;
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${pad(hours)}:${pad(minutes)}:${pad(seconds)}`;
}

/**
 * Live countdown to the next prayer.
 * Recomputes the target on settings change and on prayer rollover;
 * ticks the remaining time every second.
 */
export function useCountdown(): CountdownState {
  const { settings } = useSettings();
  const [now, setNow] = useState(() => new Date());

  // Refresh "now" once per second.
  useEffect(() => {
    const id = setInterval(() => setNow(new Date()), 1000);
    return () => clearInterval(id);
  }, []);

  // Recompute the next-prayer target whenever settings or the day changes.
  // Deliberately does NOT depend on `now` (the per-second tick lives elsewhere);
  // the target only changes when the settings change or the day rolls over.
  const dayKey = `${now.getFullYear()}-${now.getMonth()}-${now.getDate()}`;
  const target = useMemo(() => {
    void dayKey; // force recompute when the day rolls over (midnight)
    const times = getTimes(settings, new Date());
    const prayerTime = getNextPrayerTime(settings, times);
    return { prayerName: PRAYER_LABELS[getNextPrayer(times)], prayerTime };
  }, [settings, dayKey]);

  const remainingMs = Math.max(0, target.prayerTime.getTime() - now.getTime());

  return {
    prayerName: target.prayerName,
    prayerTime: target.prayerTime,
    remainingMs,
    hhmmss: formatCountdown(remainingMs),
  };
}
