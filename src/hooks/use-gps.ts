import { useState } from "react";

export type GpsStatus =
  | { state: "idle" }
  | { state: "loading" }
  | { state: "success"; latitude: number; longitude: number }
  | { state: "error"; message: string };

/** Best-effort reverse timezone from coordinates via the native Intl API. */
export function timezoneFromCoords(_lat: number, _lon: number): string | null {
  // The Intl API has no direct reverse-geocode; we return null and let the
  // caller fall back to keeping the current timezone. (A future version could
  // call a reverse-geocoding API, but this app is offline-first.)
  return null;
}

/**
 * Reads the browser's geolocation once. Resolves to { latitude, longitude }
 * or an error state. Requires the page to be served over HTTPS (or localhost).
 */
export function useGps(): {
  status: GpsStatus;
  request: () => void;
} {
  const [status, setStatus] = useState<GpsStatus>({ state: "idle" });

  const request = () => {
    if (typeof navigator === "undefined" || !navigator.geolocation) {
      setStatus({ state: "error", message: "Geolocation not supported" });
      return;
    }
    setStatus({ state: "loading" });
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        setStatus({
          state: "success",
          latitude: pos.coords.latitude,
          longitude: pos.coords.longitude,
        });
      },
      (err) => {
        setStatus({
          state: "error",
          message:
            err.code === err.PERMISSION_DENIED
              ? "Location permission denied"
              : "Unable to get location",
        });
      },
      { enableHighAccuracy: true, timeout: 10_000, maximumAge: 60_000 },
    );
  };

  return { status, request };
}
