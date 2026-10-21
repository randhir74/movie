import { describe, expect, it } from "vitest";

import {
  formatCountdown,
  formatINR,
  formatINRCompact,
  formatPercent,
  groupDigits,
  secondsToMinutes,
} from "./format";

describe("formatINR", () => {
  it("uses Indian digit grouping", () => {
    expect(formatINR(42_000_000)).toBe("₹4,20,00,000");
  });
});

describe("formatINRCompact", () => {
  it.each([
    [42_000_000, "₹4.20 Cr"],
    [27_300_000, "₹2.73 Cr"],
    [10_000_000, "₹1 Cr"],
    [2_900_000, "₹29 L"],
    [85_000, "₹85,000"],
  ])("%d -> %s", (amount, expected) => {
    expect(formatINRCompact(amount)).toBe(expected);
  });
});

describe("formatPercent", () => {
  it("rounds down so a raise never looks complete early", () => {
    expect(formatPercent(0.999)).toBe("99%");
    expect(formatPercent(0.65)).toBe("65%");
  });
});

describe("groupDigits", () => {
  it("splits into groups and handles partial input", () => {
    expect(groupDigits("9876543210", 5)).toBe("98765 43210");
    expect(groupDigits("9876543", 5)).toBe("98765 43");
    expect(groupDigits("", 5)).toBe("");
  });
});

describe("formatCountdown", () => {
  it.each([
    [21, "0:21"],
    [75, "1:15"],
    [0, "0:00"],
    [-3, "0:00"],
  ])("%d seconds -> %s", (seconds, expected) => {
    expect(formatCountdown(seconds)).toBe(expected);
  });
});

describe("secondsToMinutes", () => {
  it("rounds up so expiry is never understated", () => {
    expect(secondsToMinutes(300)).toBe(5);
    expect(secondsToMinutes(301)).toBe(6);
  });
});
