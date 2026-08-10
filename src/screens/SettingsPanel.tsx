import { useEffect, useState } from "react";
import { ScrollView, StyleSheet, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { DateHeader } from "../components/DateHeader";
import {
  SettingRow,
  SettingTextInput,
  SelectButton,
} from "../components/SettingsControls";
import {
  CALCULATION_METHODS,
  MADHABS,
  type CalculationMethodKey,
  type MadhabKey,
} from "../lib/settings-types";
import { useSettings } from "../lib/settings";
import { getTimezones } from "../lib/timezones";
import { useGps } from "../hooks/use-gps";
import { colors, spacing, type, weights } from "../theme";

const TIMEZONES = getTimezones();

/** Panel 3: calculation method, location, timezone, GPS. */
export function SettingsPanel() {
  const { settings, update } = useSettings();
  const gps = useGps();
  const [showTzPicker, setShowTzPicker] = useState(false);

  const applyGps = () => {
    gps.request();
  };

  // When GPS succeeds, update lat/lon (+ keep timezone; reverse-geocode is
  // best-effort and not available offline).
  useEffect(() => {
    if (gps.status.state === "success") {
      update({
        latitude: gps.status.latitude,
        longitude: gps.status.longitude,
      });
    }
  }, [gps.status, update]);

  return (
    <SafeAreaView style={styles.safe}>
      <ScrollView
        style={styles.scroll}
        contentContainerStyle={styles.container}
        nestedScrollEnabled
        showsVerticalScrollIndicator={false}
      >
        <DateHeader timezone={settings.timezone} />
        <Text style={styles.title}>Settings</Text>

        <SettingRow label="Location">
          <View style={styles.gpsRow}>
            <Text style={styles.gpsHint}>
              Lat {settings.latitude.toFixed(4)} · Lon {settings.longitude.toFixed(4)}
            </Text>
            <SelectButton
              label={gps.status.state === "loading" ? "Locating…" : "Use Current Location (GPS)"}
              selected={false}
              onPress={applyGps}
            />
          </View>
          {gps.status.state === "error" && (
            <Text style={styles.gpsError}>{gps.status.message}</Text>
          )}
        </SettingRow>

        <SettingRow label="Location (latitude)">
          <SettingTextInput
            value={String(settings.latitude)}
            onChangeText={(t) => {
              const lat = Number(t);
              if (Number.isFinite(lat) && lat >= -90 && lat <= 90) {
                update({ latitude: lat });
              }
            }}
            placeholder="38.4088"
          />
        </SettingRow>

        <SettingRow label="Location (longitude)">
          <SettingTextInput
            value={String(settings.longitude)}
            onChangeText={(t) => {
              const lon = Number(t);
              if (Number.isFinite(lon) && lon >= -180 && lon <= 180) {
                update({ longitude: lon });
              }
            }}
            placeholder="-121.3716"
          />
        </SettingRow>

        <SettingRow label="Timezone">
          <View style={styles.chips}>
            <SelectButton
              label={settings.timezone}
              selected={!showTzPicker}
              onPress={() => setShowTzPicker((v) => !v)}
            />
          </View>
          {showTzPicker && (
            <ScrollView style={styles.tzList} nestedScrollEnabled>
              {TIMEZONES.map((tz) => (
                <SelectButton
                  key={tz}
                  label={tz}
                  selected={settings.timezone === tz}
                  onPress={() => {
                    update({ timezone: tz });
                    setShowTzPicker(false);
                  }}
                />
              ))}
            </ScrollView>
          )}
        </SettingRow>

        <SettingRow label="Calculation method">
          <View style={styles.chips}>
            {(Object.keys(CALCULATION_METHODS) as CalculationMethodKey[]).map(
              (key) => (
                <SelectButton
                  key={key}
                  label={CALCULATION_METHODS[key].label}
                  selected={settings.method === key}
                  onPress={() => update({ method: key })}
                />
              ),
            )}
          </View>
        </SettingRow>

        <SettingRow label="Madhab (Asr calculation)">
          <View style={styles.chips}>
            {(Object.keys(MADHABS) as MadhabKey[]).map((key) => (
              <SelectButton
                key={key}
                label={MADHABS[key].label}
                selected={settings.madhab === key}
                onPress={() => update({ madhab: key })}
              />
            ))}
          </View>
        </SettingRow>
      </ScrollView>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  safe: {
    flex: 1,
    backgroundColor: colors.background,
  },
  scroll: {
    flex: 1,
  },
  container: {
    paddingHorizontal: spacing.lg,
    paddingVertical: spacing.md,
  },
  title: {
    color: colors.text,
    fontSize: type.title,
    fontWeight: weights.semibold,
    marginBottom: spacing.lg,
  },
  chips: {
    flexDirection: "row",
    flexWrap: "wrap",
    gap: spacing.sm,
  },
  gpsRow: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    gap: spacing.md,
    marginBottom: spacing.sm,
  },
  gpsHint: {
    color: colors.textMuted,
    fontSize: type.small,
  },
  gpsError: {
    color: "#E57373",
    fontSize: type.small,
    marginTop: spacing.xs,
  },
  tzList: {
    maxHeight: 240,
    marginTop: spacing.sm,
    gap: spacing.xs,
  },
});
