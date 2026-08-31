import { StyleSheet, Text, View } from "react-native";
import { colors, spacing, type, weights } from "../theme";
import type { CountdownState } from "../hooks/use-countdown";

interface CountdownProps {
  countdown: CountdownState;
}

/**
 * The default glance view: huge countdown to the next prayer,
 * the prayer's name, and its time.
 */
export function Countdown({ countdown }: CountdownProps) {
  return (
    <View style={styles.container}>
      <Text style={styles.prayerName}>{countdown.prayerName}</Text>
      <Text
        style={styles.countdown}
        accessibilityLabel={`${countdown.hhmmss} until ${countdown.prayerName}`}
      >
        {countdown.hhmmss}
      </Text>
      <Text style={styles.prayerTime}>
        {countdown.prayerTime.toLocaleTimeString([], {
          hour: "numeric",
          minute: "2-digit",
        })}
      </Text>
    </View>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    alignItems: "center",
    justifyContent: "center",
    gap: spacing.md,
  },
  prayerName: {
    color: colors.text,
    fontSize: type.prayerName,
    fontWeight: weights.medium,
    letterSpacing: 2,
    textTransform: "uppercase",
  },
  countdown: {
    color: colors.accent,
    fontSize: type.countdown,
    fontWeight: weights.bold,
    fontVariant: ["tabular-nums"],
    letterSpacing: 4,
  },
  prayerTime: {
    color: colors.textMuted,
    fontSize: type.body,
    fontWeight: weights.medium,
  },
});
