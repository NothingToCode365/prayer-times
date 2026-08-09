import {
  TabList,
  Tabs,
  TabSlot,
  TabTrigger,
  TabTriggerSlotProps,
} from "expo-router/ui";
import {
  Image,
  ImageSourcePropType,
  Pressable,
  StyleSheet,
  Text,
} from "react-native";

const ACTIVE_COLOR = "#007AFF";
const INACTIVE_COLOR = "#1C1C1E";

type TabButtonProps = TabTriggerSlotProps & {
  icon: ImageSourcePropType;
  label: string;
};

function TabButton({ icon, label, isFocused, ...props }: TabButtonProps) {
  const color = isFocused ? ACTIVE_COLOR : INACTIVE_COLOR;

  return (
    <Pressable
      {...props}
      style={[styles.tabButton, isFocused && styles.tabButtonActive]}
    >
      <Image source={icon} style={[styles.icon, { tintColor: color }]} />
      <Text style={[styles.label, { color }]}>{label}</Text>
    </Pressable>
  );
}

export default function AppTabs() {
  return (
    <Tabs style={styles.tabs}>
      <TabSlot />
      <TabList style={styles.tabList}>
        <TabTrigger name="index" href="/" asChild>
          <TabButton
            icon={require("@/assets/images/tabIcons/home.png")}
            label="Prayer"
          />
        </TabTrigger>
        <TabTrigger name="schedule" href="/schedule" asChild>
          <TabButton
            icon={require("@/assets/images/tabIcons/explore.png")}
            label="Schedule"
          />
        </TabTrigger>
        <TabTrigger name="settings" href="/settings" asChild>
          <TabButton
            icon={require("@/assets/images/tabIcons/home.png")}
            label="Settings"
          />
        </TabTrigger>
      </TabList>
    </Tabs>
  );
}

const styles = StyleSheet.create({
  tabs: {
    flex: 1,
  },
  tabList: {
    position: "absolute",
    bottom: 24,
    alignSelf: "center",
    flexDirection: "row",
    alignItems: "center",
    gap: 4,
    padding: 6,
    borderRadius: 999,
    backgroundColor: "rgba(255, 255, 255, 0.92)",
    boxShadow: "0 4px 16px rgba(0, 0, 0, 0.12)",
  },
  tabButton: {
    alignItems: "center",
    justifyContent: "center",
    gap: 2,
    paddingVertical: 8,
    paddingHorizontal: 16,
    borderRadius: 999,
  },
  tabButtonActive: {
    backgroundColor: "#E5E5EA",
  },
  icon: {
    width: 22,
    height: 22,
  },
  label: {
    fontSize: 12,
    fontWeight: "500",
  },
});
