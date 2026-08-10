import { ScrollView, StyleSheet, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { PrayerList } from "../components/PrayerList";
import { DateHeader } from "../components/DateHeader";
import { getDailySchedule, getNextPrayer, getTimes } from "../lib/prayer-times";
import { useSettings } from "../lib/settings";
import { colors, spacing, type, weights } from "../theme";

/** Panel 2: today's five prayers, next highlighted. Scrollable list. */
export function SchedulePanel() {
  const { settings } = useSettings();
  const now = new Date();
  const schedule = getDailySchedule(settings, now);
  const nextPrayer = getNextPrayer(getTimes(settings, now), now);

  return (
    <SafeAreaView style={styles.safe}>
      <View style={styles.container}>
        <DateHeader timezone={settings.timezone} />
        <Text style={styles.title}>Today&apos;s Prayers</Text>
        <ScrollView
          style={styles.listScroll}
          contentContainerStyle={styles.listContent}
          nestedScrollEnabled
          showsVerticalScrollIndicator={false}
        >
          <PrayerList
            entries={schedule}
            nextPrayer={nextPrayer}
            timezone={settings.timezone}
          />
        </ScrollView>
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
    gap: spacing.lg,
  },
  title: {
    color: colors.text,
    fontSize: type.title,
    fontWeight: weights.semibold,
  },
  listScroll: {
    flex: 1,
  },
  listContent: {
    paddingBottom: spacing.lg,
  },
});
