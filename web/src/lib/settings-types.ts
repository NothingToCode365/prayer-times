import {
  CalculationMethod,
  Madhab as MadhabValue,
  type CalculationParameters,
} from "adhan";

/**
 * The set of calculation methods we expose in Settings.
 * Key = adhan CalculationMethod key; label = human-readable name.
 */
export const CALCULATION_METHODS: Record<
  string,
  { label: string; params: () => CalculationParameters }
> = {
  NorthAmerica: { label: "North America (ISNA)", params: CalculationMethod.NorthAmerica },
  MoonsightingCommittee: { label: "Moonsighting Committee", params: CalculationMethod.MoonsightingCommittee },
  MuslimWorldLeague: { label: "Muslim World League", params: CalculationMethod.MuslimWorldLeague },
  Egyptian: { label: "Egyptian General Authority", params: CalculationMethod.Egyptian },
  Karachi: { label: "Univ. of Islamic Sciences, Karachi", params: CalculationMethod.Karachi },
  UmmAlQura: { label: "Umm al-Qura, Makkah", params: CalculationMethod.UmmAlQura },
  Dubai: { label: "Dubai", params: CalculationMethod.Dubai },
  Qatar: { label: "Qatar", params: CalculationMethod.Qatar },
  Kuwait: { label: "Kuwait", params: CalculationMethod.Kuwait },
  Singapore: { label: "Singapore", params: CalculationMethod.Singapore },
  Tehran: { label: "Tehran", params: CalculationMethod.Tehran },
  Turkey: { label: "Turkey (Diyanet)", params: CalculationMethod.Turkey },
  Other: { label: "Custom", params: CalculationMethod.Other },
};

export type CalculationMethodKey = keyof typeof CALCULATION_METHODS;

export const MADHABS: Record<string, { label: string; value: string }> = {
  Shafi: { label: "Shafi (earlier Asr)", value: MadhabValue.Shafi },
  Hanafi: { label: "Hanafi (later Asr)", value: MadhabValue.Hanafi },
};

export type MadhabKey = keyof typeof MADHABS;

/** User-configurable settings, persisted to localStorage. */
export interface PrayerSettings {
  /** Latitude in decimal degrees, [-90, 90] */
  latitude: number;
  /** Longitude in decimal degrees, [-180, 180] */
  longitude: number;
  /** IANA timezone identifier for display formatting, e.g. "America/Los_Angeles" */
  timezone: string;
  /** Calculation method key into CALCULATION_METHODS */
  method: CalculationMethodKey;
  /** Madhab key into MADHABS */
  madhab: MadhabKey;
}

export const DEFAULT_SETTINGS: PrayerSettings = {
  latitude: 38.4088, // Elk Grove, CA
  longitude: -121.3716,
  timezone: "America/Los_Angeles",
  method: "NorthAmerica",
  madhab: "Shafi",
};
