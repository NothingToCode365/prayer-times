import { useSyncExternalStore } from "react";
import {
  CALCULATION_METHODS,
  DEFAULT_SETTINGS,
  MADHABS,
  type PrayerSettings,
} from "./settings-types";

const STORAGE_KEY = "prayer-times.settings.v1";

/**
 * Minimal storage abstraction so the module works in Node tests
 * (no localStorage) and in the browser. Keeps the persistence logic
 * pure and unit-testable.
 */
export interface SettingsStorage {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
}

/** In-memory fallback used when no storage is available (SSR/tests). */
const memoryStorage: SettingsStorage = (() => {
  const map = new Map<string, string>();
  return {
    getItem: (k) => map.get(k) ?? null,
    setItem: (k, v) => {
      map.set(k, v);
    },
  };
})();

function resolveStorage(): SettingsStorage {
  if (typeof window !== "undefined" && typeof window.localStorage !== "undefined") {
    return window.localStorage;
  }
  return memoryStorage;
}

/** True when the value is a real PrayerSettings (guards against corrupt storage). */
export function isValidSettings(value: unknown): value is PrayerSettings {
  if (typeof value !== "object" || value === null) return false;
  const s = value as Record<string, unknown>;
  return (
    typeof s.latitude === "number" &&
    Number.isFinite(s.latitude) &&
    s.latitude >= -90 &&
    s.latitude <= 90 &&
    typeof s.longitude === "number" &&
    Number.isFinite(s.longitude) &&
    s.longitude >= -180 &&
    s.longitude <= 180 &&
    typeof s.timezone === "string" &&
    s.timezone.length > 0 &&
    typeof s.method === "string" &&
    s.method in CALCULATION_METHODS &&
    typeof s.madhab === "string" &&
    s.madhab in MADHABS
  );
}

/** Load settings from storage, falling back to defaults on missing/corrupt data. */
export function loadSettings(storage: SettingsStorage = resolveStorage()): PrayerSettings {
  try {
    const raw = storage.getItem(STORAGE_KEY);
    if (!raw) return { ...DEFAULT_SETTINGS };
    const parsed: unknown = JSON.parse(raw);
    return isValidSettings(parsed) ? { ...parsed } : { ...DEFAULT_SETTINGS };
  } catch {
    return { ...DEFAULT_SETTINGS };
  }
}

/** Persist settings to storage. */
export function saveSettings(
  settings: PrayerSettings,
  storage: SettingsStorage = resolveStorage(),
): void {
  storage.setItem(STORAGE_KEY, JSON.stringify(settings));
}

/* ------------------------------------------------------------------ */
/* Reactive store: single source of truth, subscribed via useSyncExternalStore */
/* ------------------------------------------------------------------ */

let currentSettings: PrayerSettings = loadSettings();
const listeners = new Set<() => void>();

function emit(): void {
  for (const listener of listeners) listener();
}

/**
 * Replace settings and persist to storage.
 * This is the ONLY mutation path — components never write to storage directly.
 */
export function setSettings(next: PrayerSettings): void {
  currentSettings = next;
  saveSettings(next);
  emit();
}

/** Partial update convenience. */
export function updateSettings(patch: Partial<PrayerSettings>): void {
  setSettings({ ...currentSettings, ...patch });
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/** Return the same reference until it actually changes (useSyncExternalStore contract). */
function getSnapshot(): PrayerSettings {
  return currentSettings;
}

/**
 * React hook: reactive settings state.
 * - Loads from storage at module init (defaults on missing/corrupt)
 * - update() patches + persists + notifies all subscribers
 */
export function useSettings(): {
  settings: PrayerSettings;
  update: (patch: Partial<PrayerSettings>) => void;
} {
  const settings = useSyncExternalStore(subscribe, getSnapshot, getSnapshot);
  return { settings, update: updateSettings };
}

/** Non-reactive helper for places that need current settings once. */
export function getCurrentSettings(): PrayerSettings {
  return currentSettings;
}

/** Re-read from storage (used on boot / cross-tab storage events). */
export function refreshFromStorage(): void {
  currentSettings = loadSettings();
  emit();
}
