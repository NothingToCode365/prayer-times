/**
 * Timezone utilities.
 *
 * The predefined timezone list comes from `Intl.supportedValuesOf('timeZone')`
 * — the same IANA tz database that Wikipedia's "List of tz database time
 * zones" table is generated from, always current in the runtime, no
 * maintenance or bundled data needed.
 */

/** All IANA timezone identifiers supported by the runtime, sorted. */
export function getTimezones(): string[] {
  try {
    const zones = Intl.supportedValuesOf("timeZone");
    return [...zones].sort((a, b) => a.localeCompare(b));
  } catch {
    // Very old runtimes: fall back to a minimal common set.
    return [
      "America/Los_Angeles",
      "America/New_York",
      "America/Chicago",
      "America/Denver",
      "Europe/London",
      "Europe/Paris",
      "UTC",
    ];
  }
}

/** True if the string is a valid IANA timezone identifier. */
export function isValidTimezone(tz: string): boolean {
  try {
    // Formatting with an invalid timezone throws a RangeError.
    new Intl.DateTimeFormat("en-US", { timeZone: tz });
    return true;
  } catch {
    return false;
  }
}
