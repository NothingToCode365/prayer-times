import { describe, it, expect, beforeEach } from "vitest";
import {
  isValidSettings,
  loadSettings,
  saveSettings,
  getCurrentSettings,
  updateSettings,
  refreshFromStorage,
  type SettingsStorage,
} from "../../src/lib/settings";
import { DEFAULT_SETTINGS } from "../../src/lib/settings-types";

/** In-memory storage for tests. */
function makeStorage(): SettingsStorage {
  const map = new Map<string, string>();
  return {
    getItem: (k) => map.get(k) ?? null,
    setItem: (k, v) => {
      map.set(k, v);
    },
  };
}

describe("settings lib", () => {
  let storage: SettingsStorage;

  beforeEach(() => {
    storage = makeStorage();
  });

  it("falls back to defaults when storage is empty", () => {
    const loaded = loadSettings(storage);
    expect(loaded).toEqual(DEFAULT_SETTINGS);
  });

  it("loads stored settings", () => {
    const custom: typeof DEFAULT_SETTINGS = {
      latitude: 37.7749,
      longitude: -122.4194,
      timezone: "America/Los_Angeles",
      method: "UmmAlQura",
      madhab: "Hanafi",
    };
    saveSettings(custom, storage);
    expect(loadSettings(storage)).toEqual(custom);
  });

  it("falls back to defaults on corrupt JSON", () => {
    storage.setItem("prayer-times.settings.v1", "{not valid json!!");
    expect(loadSettings(storage)).toEqual(DEFAULT_SETTINGS);
  });

  it("falls back to defaults on invalid shape (bad lat)", () => {
    storage.setItem(
      "prayer-times.settings.v1",
      JSON.stringify({ ...DEFAULT_SETTINGS, latitude: 999 }),
    );
    expect(loadSettings(storage)).toEqual(DEFAULT_SETTINGS);
  });

  it("falls back to defaults on unknown method key", () => {
    storage.setItem(
      "prayer-times.settings.v1",
      JSON.stringify({ ...DEFAULT_SETTINGS, method: "NotARealMethod" }),
    );
    expect(loadSettings(storage)).toEqual(DEFAULT_SETTINGS);
  });

  it("isValidSettings accepts good values and rejects bad ones", () => {
    expect(isValidSettings(DEFAULT_SETTINGS)).toBe(true);
    expect(isValidSettings(null)).toBe(false);
    expect(isValidSettings({})).toBe(false);
    expect(isValidSettings({ ...DEFAULT_SETTINGS, longitude: 181 })).toBe(false);
    expect(isValidSettings({ ...DEFAULT_SETTINGS, madhab: "nope" })).toBe(false);
  });

  describe("reactive store", () => {
    it("getCurrentSettings returns defaults initially", () => {
      expect(getCurrentSettings()).toEqual(DEFAULT_SETTINGS);
    });

    it("updateSettings patches and persists", () => {
      updateSettings({ method: "UmmAlQura" });
      expect(getCurrentSettings().method).toBe("UmmAlQura");
      // persisted to storage
      expect(loadSettings()).toEqual({ ...DEFAULT_SETTINGS, method: "UmmAlQura" });
      // reset for other tests
      refreshFromStorage();
    });

    it("refreshFromStorage re-reads persisted values", () => {
      saveSettings({ ...DEFAULT_SETTINGS, madhab: "Hanafi" });
      refreshFromStorage();
      expect(getCurrentSettings().madhab).toBe("Hanafi");
      refreshFromStorage();
    });
  });
});
