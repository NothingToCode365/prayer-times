import { StyleSheet, View } from "react-native";
import { Carousel } from "../components/Carousel";
import { CountdownPanel } from "../screens/CountdownPanel";
import { SchedulePanel } from "../screens/SchedulePanel";
import { SettingsPanel } from "../screens/SettingsPanel";
import { colors } from "../theme";

/**
 * Root layout: the three panels live in a horizontal carousel.
 * Panels are plain components (no nested navigators — React Navigation
 * forbids multiple navigators under one container); the dots navigate.
 */
export default function RootLayout() {
  return (
    <View style={styles.root}>
      <Carousel
        initialIndex={0}
        pages={[
          { key: "countdown", label: "Prayer", render: () => <CountdownPanel /> },
          { key: "schedule", label: "Schedule", render: () => <SchedulePanel /> },
          { key: "settings", label: "Settings", render: () => <SettingsPanel /> },
        ]}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
    backgroundColor: colors.background,
  },
});
