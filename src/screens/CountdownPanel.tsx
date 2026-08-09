import { StyleSheet, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Countdown } from "../components/Countdown";
import { DateHeader } from "../components/DateHeader";
import { useCountdown } from "../hooks/use-countdown";
import { useSettings } from "../lib/settings";
import { colors, spacing } from "../theme";

/** Panel 1: big countdown to the next prayer + date/time header. */
export function CountdownPanel() {
  const { settings } = useSettings();
  const countdown = useCountdown();

  return (
    <SafeAreaView style={styles.safe}>
      <View style={styles.container}>
        <DateHeader timezone={settings.timezone} />
        <Countdown countdown={countdown} />
      </View>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
    backgroundColor: colors.background,
  },
  container: {
    flex: 1,
    paddingHorizontal: spacing.lg,
  },
});
