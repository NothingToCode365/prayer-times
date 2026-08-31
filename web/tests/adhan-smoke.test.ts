import { describe, it, expect } from "vitest";
import { Coordinates, CalculationMethod, PrayerTimes, Madhab } from "adhan";

// Known-good reference: Elk Grove, CA (38.4088, -121.3716), ISNA method, 2026-08-09
describe("adhan verification", () => {
  it("computes expected prayer times for Elk Grove on 2026-08-09", () => {
    const coords = new Coordinates(38.4088, -121.3716);
    const params = CalculationMethod.NorthAmerica();
    params.madhab = Madhab.Shafi;
    const times = new PrayerTimes(coords, new Date(2026, 7, 9), params);

    const tz = "America/Los_Angeles";
    const fmt = (d: Date) =>
      new Intl.DateTimeFormat("en-US", {
        hour: "numeric",
        minute: "2-digit",
        timeZone: tz,
      }).format(d);

    expect(fmt(times.fajr)).toBe("4:53 AM");
    expect(fmt(times.dhuhr)).toBe("1:12 PM");
    expect(fmt(times.asr)).toBe("4:59 PM");
    expect(fmt(times.maghrib)).toBe("8:07 PM");
    expect(fmt(times.isha)).toBe("9:28 PM");
  });
});
