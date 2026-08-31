import { describe, it, expect } from "vitest";
import {
  getTimes,
  getNextPrayer,
  getNextPrayerTime,
  getDailySchedule,
  formatTime,
  getCalculationParams,
} from "../../src/lib/prayer-times";
import { DEFAULT_SETTINGS } from "../../src/lib/settings-types";

const TZ = DEFAULT_SETTINGS.timezone; // America/Los_Angeles
const fmt = (d: Date) => formatTime(d, TZ);

// Reference values verified against adhan for Elk Grove, CA on 2026-08-09 (ISNA/Shafi)
describe("prayer-times lib", () => {
  it("computes today's schedule with expected Elk Grove times", () => {
    const schedule = getDailySchedule(DEFAULT_SETTINGS, new Date(2026, 7, 9));
    const byName = Object.fromEntries(schedule.map((e) => [e.prayer, e.time]));
    expect(fmt(byName.fajr)).toBe("4:53 AM");
    expect(fmt(byName.dhuhr)).toBe("1:12 PM");
    expect(fmt(byName.asr)).toBe("4:59 PM");
    expect(fmt(byName.maghrib)).toBe("8:07 PM");
    expect(fmt(byName.isha)).toBe("9:28 PM");
  });

  it("returns the correct next prayer during the day", () => {
    // 2:00 PM PDT Aug 9 → next is Asr at 4:59 PM
    const now = new Date("2026-08-09T21:00:00Z");
    const times = getTimes(DEFAULT_SETTINGS, now);
    expect(getNextPrayer(times, now)).toBe("asr");
    expect(fmt(getNextPrayerTime(DEFAULT_SETTINGS, times, now))).toBe("4:59 PM");
  });

  it("rolls over to tomorrow's Fajr after Isha", () => {
    // 11:00 PM PDT Aug 9 → next is tomorrow's Fajr (~4:53 AM)
    const now = new Date("2026-08-10T06:00:00Z");
    const times = getTimes(DEFAULT_SETTINGS, now);
    expect(getNextPrayer(times, now)).toBe("fajr");
    const nextTime = getNextPrayerTime(DEFAULT_SETTINGS, times, now);
    expect(nextTime.getDate()).toBe(10); // tomorrow
    expect(fmt(nextTime)).toBe("4:54 AM"); // Aug 10 Fajr (sun ~1min later than Aug 9's 4:53)
  });

  it("returns Fajr before Fajr time (early morning)", () => {
    // 3:00 AM PDT Aug 9 → next is Fajr at 4:53 AM
    const now = new Date("2026-08-09T10:00:00Z");
    const times = getTimes(DEFAULT_SETTINGS, now);
    expect(getNextPrayer(times, now)).toBe("fajr");
    expect(fmt(getNextPrayerTime(DEFAULT_SETTINGS, times, now))).toBe("4:53 AM");
  });

  it("builds calculation params from settings (method + madhab)", () => {
    const params = getCalculationParams(DEFAULT_SETTINGS);
    expect(params.madhab).toBe("shafi");
    // NorthAmerica method: fajrAngle 15°, ishaAngle 15°
    expect(params.fajrAngle).toBe(15);
    expect(params.ishaAngle).toBe(15);
  });

  it("honors a different method (Umm al-Qura gives earlier Fajr)", () => {
    const settings = { ...DEFAULT_SETTINGS, method: "UmmAlQura" as const };
    const times = getTimes(settings, new Date(2026, 7, 9));
    // Umm al-Qura fajr angle 18.5° → sun further below horizon → EARLIER Fajr than ISNA's 15°
    const isna = getTimes(DEFAULT_SETTINGS, new Date(2026, 7, 9));
    expect(times.fajr.getTime()).toBeLessThan(isna.fajr.getTime());
  });

  describe("DST transitions", () => {
    it("handles spring-forward (Mar 8 2026: PST → PDT, Fajr jumps +1h)", () => {
      const before = getTimes(DEFAULT_SETTINGS, new Date(2026, 2, 7));
      const after = getTimes(DEFAULT_SETTINGS, new Date(2026, 2, 8));
      // Wall-clock Fajr should jump by ~1 hour across spring-forward
      expect(fmt(after.fajr)).toBe("6:15 AM");
      expect(fmt(before.fajr)).toBe("5:16 AM");
    });

    it("handles fall-back (Nov 1 2026: PDT → PST, Fajr drops ~1h)", () => {
      const before = getTimes(DEFAULT_SETTINGS, new Date(2026, 9, 31));
      const after = getTimes(DEFAULT_SETTINGS, new Date(2026, 10, 1));
      expect(fmt(before.fajr)).toBe("6:17 AM");
      expect(fmt(after.fajr)).toBe("5:18 AM");
    });
  });

  describe("midnight rollover", () => {
    it("after Isha, next prayer is tomorrow's Fajr (not 'none')", () => {
      // 11:30 PM PDT Aug 9 — after Isha (9:28 PM)
      const now = new Date("2026-08-10T06:30:00Z");
      const times = getTimes(DEFAULT_SETTINGS, now);
      expect(getNextPrayer(times, now)).toBe("fajr");
      const next = getNextPrayerTime(DEFAULT_SETTINGS, times, now);
      expect(next.getDate()).toBe(10);
      // The countdown should be a positive number of hours (not 0/negative)
      expect(next.getTime() - now.getTime()).toBeGreaterThan(0);
    });
  });
});
