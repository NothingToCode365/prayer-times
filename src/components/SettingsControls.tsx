import { Pressable, StyleSheet, Text, TextInput, View } from "react-native";
import { colors, spacing, type, weights } from "../theme";

interface SettingRowProps {
  label: string;
  children: React.ReactNode;
}

export function SettingRow({ label, children }: SettingRowProps) {
  return (
    <View style={styles.row}>
      <Text style={styles.label}>{label}</Text>
      {children}
    </View>
  );
}

export function SettingTextInput({
  value,
  onChangeText,
  placeholder,
  keyboardType = "decimal-pad",
}: {
  value: string;
  onChangeText: (text: string) => void;
  placeholder?: string;
  keyboardType?: "decimal-pad" | "default";
}) {
  return (
    <TextInput
      style={styles.input}
      value={value}
      onChangeText={onChangeText}
      placeholder={placeholder}
      placeholderTextColor={colors.textMuted}
      keyboardType={keyboardType}
      autoCapitalize="none"
      autoCorrect={false}
    />
  );
}

export function SelectButton({
  label,
  selected,
  onPress,
}: {
  label: string;
  selected: boolean;
  onPress: () => void;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ selected }}
      onPress={onPress}
      style={[styles.selectButton, selected && styles.selectButtonSelected]}
    >
      <Text style={[styles.selectButtonText, selected && styles.selectButtonTextSelected]}>
        {label}
      </Text>
    </Pressable>
  );
}

const styles = StyleSheet.create({
  row: {
    gap: spacing.sm,
    marginBottom: spacing.lg,
  },
  label: {
    color: colors.textMuted,
    fontSize: type.small,
    fontWeight: weights.medium,
  },
  input: {
    backgroundColor: colors.surface,
    color: colors.text,
    fontSize: type.body,
    fontWeight: weights.medium,
    paddingVertical: spacing.sm + 2,
    paddingHorizontal: spacing.md,
    borderRadius: 8,
    borderWidth: 1,
    borderColor: colors.border,
  },
  selectButton: {
    paddingVertical: spacing.sm,
    paddingHorizontal: spacing.md,
    borderRadius: 8,
    borderWidth: 1,
    borderColor: colors.border,
  },
  selectButtonSelected: {
    borderColor: colors.accent,
    backgroundColor: colors.accent + "22",
  },
  selectButtonText: {
    color: colors.textMuted,
    fontSize: type.small,
    fontWeight: weights.medium,
  },
  selectButtonTextSelected: {
    color: colors.accent,
  },
});
