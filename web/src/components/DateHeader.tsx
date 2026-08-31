import { useEffect, useState } from "react";
import { StyleSheet, Text, View } from "react-native";
import { colors, spacing, type, weights } from "../theme";
import { getHijriDate, type HijriDate } from "../lib/hijri";

interface DateHeaderProps {
  /** IANA timezone for the Gregorian clock, e.g. "America/Los_Angeles" */
  timezone: string;
}

function useNow(minutesTick: boolean) {
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const intervalMs = minutesTick ? 30_000 : 1_000;
    const id = setInterval(() => setNow(new Date()), intervalMs);
    return () => clearInterval(id);
  }, [minutesTick]);
  return now;
}

/**
 * Current date + time in Gregorian and Hijri, updating live.
 * Formatting always uses the settings timezone (never device-local).
 */
export function DateHeader({ timezone }: DateHeaderProps) {
  const now = useNow(true);
  const gregorian = new Intl.DateTimeFormat("en-US", {
    weekday: "long",
    month: "long",
    day: "numeric",
    year: "numeric",
    timeZone: timezone,
  }).format(now);
  const clock = new Intl.DateTimeFormat("en-US", {
    hour: "numeric",
    minute: "2-digit",
    timeZone: timezone,
  }).format(now);
  const hijri: HijriDate = getHijriDate(now);

  return (
    <View style={styles.container}>
      <View style={styles.row}>
        <Text style={styles.gregorian}>{gregorian}</Text>
        <Text style={styles.clock}>{clock}</Text>
      </View>
      <Text style={styles.hijri}>{hijri.label}</Text>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    alignItems: "center",
    gap: spacing.xs,
    paddingVertical: spacing.sm,
  },
  row: {
    flexDirection: "row",
    alignItems: "baseline",
    gap: spacing.md,
  },
  gregorian: {
    color: colors.textMuted,
    fontSize: type.body,
    fontWeight: weights.medium,
  },
  clock: {
    color: colors.text,
    fontSize: type.body,
    fontWeight: weights.semibold,
    fontVariant: ["tabular-nums"],
  },
  hijri: {
    color: colors.accentAlt,
    fontSize: type.small,
    fontWeight: weights.medium,
  },
});
