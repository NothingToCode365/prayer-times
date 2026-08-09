/**
 * Hijri (Islamic) date helpers.
 *
 * Uses the native Intl islamic calendar (Umm al-Qura variant), which is
 * built into V8/Node/browsers — no extra dependency. adhan v4.4.4 does
 * NOT ship a Hijri calendar, so this is our source for the Hijri date.
 */

export interface HijriDate {
  /** Hijri day of month, 1-30 */
  day: number;
  /** Hijri month name in English, e.g. "Ramadan" */
  month: string;
  /** Hijri year, e.g. 1448 */
  year: number;
  /** Full label, e.g. "Safar 26, 1448 AH" */
  label: string;
}

const hijriFormatter = new Intl.DateTimeFormat("en-US-u-ca-islamic-umalqura", {
  day: "numeric",
  month: "long",
  year: "numeric",
});

// Reuse the formatter's resolved parts for structured output.
const partsFormatter = new Intl.DateTimeFormat("en-US-u-ca-islamic-umalqura", {
  day: "numeric",
  month: "long",
  year: "numeric",
});

/** Return the current Hijri date (day, month name, year, label). */
export function getHijriDate(date: Date = new Date()): HijriDate {
  const parts = partsFormatter.formatToParts(date);
  const day = Number(parts.find((p) => p.type === "day")?.value ?? 0);
  const month = parts.find((p) => p.type === "month")?.value ?? "";
  const year = Number(parts.find((p) => p.type === "year")?.value ?? 0);

  return {
    day,
    month,
    year,
    label: hijriFormatter.format(date),
  };
}
