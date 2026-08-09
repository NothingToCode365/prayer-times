import { describe, it, expect } from "vitest";
import { formatCountdown } from "../../src/hooks/use-countdown";

describe("formatCountdown", () => {
  it("formats zero as 00:00:00", () => {
    expect(formatCountdown(0)).toBe("00:00:00");
  });

  it("formats sub-minute durations", () => {
    expect(formatCountdown(42_000)).toBe("00:00:42");
  });

  it("formats minutes and seconds", () => {
    expect(formatCountdown(2 * 60_000 + 30_000)).toBe("00:02:30");
  });

  it("formats hours", () => {
    expect(formatCountdown(3 * 3_600_000 + 15 * 60_000 + 7_000)).toBe("03:15:07");
  });

  it("clamps negative values to zero", () => {
    expect(formatCountdown(-5000)).toBe("00:00:00");
  });
});
