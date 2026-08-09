import { StyleSheet, Text, View } from "react-native";
import { colors, spacing, type, weights } from "../theme";
import type { DailyPrayer } from "../lib/prayer-times";

export interface ScheduleEntry {
  prayer: DailyPrayer;
  time: Date;
}

interface PrayerListProps {
  entries: ScheduleEntry[];
  /** The prayer to highlight as "next" */
  nextPrayer?: DailyPrayer;
  /** IANA timezone for formatting */
  timezone: string;
}

/** Today's five daily prayers with times; the next prayer highlighted. */
export function PrayerList({ entries, nextPrayer, timezone }: PrayerListProps) {
  return (
    <View style={styles.list}>
      {entries.map(({ prayer, time }) => {
        const isNext = prayer === nextPrayer;
        const label = prayer[0].toUpperCase() + prayer.slice(1);
        return (
          <View
            key={prayer}
            style={[styles.row, isNext && styles.rowNext]}
            accessibilityLabel={`${label} at ${formatTime(time, timezone)}${isNext ? ", next" : ""}`}
          >
            <Text style={[styles.prayerName, isNext && styles.prayerNameNext]}>
              {label}
            </Text>
            <Text style={[styles.prayerTime, isNext && styles.prayerTimeNext]}>
              {formatTime(time, timezone)}
            </Text>
          </View>
        );
      })}
    </View>
  );
}

function formatTime(date: Date, timezone: string): string {
  return new Intl.DateTimeFormat("en-US", {
    hour: "numeric",
    minute: "2-digit",
    timeZone: timezone,
  }).format(date);
}

const styles = StyleSheet.create({
  list: {
    gap: spacing.sm,
  },
  row: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    paddingVertical: spacing.md,
    paddingHorizontal: spacing.lg,
    borderRadius: 12,
    backgroundColor: colors.surface,
  },
  rowNext: {
    backgroundColor: colors.accent + "22", // subtle accent tint
    borderWidth: 1,
    borderColor: colors.accent,
  },
  prayerName: {
    color: colors.text,
    fontSize: type.body,
    fontWeight: weights.medium,
  },
  prayerNameNext: {
    color: colors.accent,
    fontWeight: weights.semibold,
  },
  prayerTime: {
    color: colors.textMuted,
    fontSize: type.body,
    fontWeight: weights.medium,
    fontVariant: ["tabular-nums"],
  },
  prayerTimeNext: {
    color: colors.text,
    fontWeight: weights.semibold,
  },
});
