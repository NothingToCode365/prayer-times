/**
 * Design tokens for the prayer-times wall display.
 * Dark, high-contrast theme — readable from across the room, night-friendly.
 * Semantic tokens only; components never use raw hex values.
 */

export const colors = {
  /** Near-black background — the app's base. */
  background: "#0B0E11",
  /** Slightly elevated surface (cards, panels). */
  surface: "#151A20",
  /** Primary text — near-white, high contrast on background. */
  text: "#F5F7FA",
  /** Secondary text (labels, dates). */
  textMuted: "#9AA5B1",
  /** Accent for the "next prayer" highlight / countdown. */
  accent: "#4FC3F7",
  /** Accent for the current date/time header. */
  accentAlt: "#81C784",
  /** Hairline borders. */
  border: "#2A323C",
} as const;

export type ThemeColor = keyof typeof colors;

/** Spacing scale (4px base). */
export const spacing = {
  xs: 4,
  sm: 8,
  md: 16,
  lg: 24,
  xl: 32,
  xxl: 48,
} as const;

/** Type scale — large for glanceability from across the room. */
export const type = {
  /** Huge countdown numerals (e.g. "02:14:37"). */
  countdown: 96,
  /** Prayer name (e.g. "Maghrib"). */
  prayerName: 40,
  /** Panel titles. */
  title: 28,
  /** Body / schedule rows. */
  body: 20,
  /** Labels, dates, secondary info. */
  small: 16,
} as const;

/** Font weights used consistently. */
export const weights = {
  regular: "400",
  medium: "500",
  semibold: "600",
  bold: "700",
} as const;
