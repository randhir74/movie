/**
 * Indian currency and number formatting. Amounts are in rupees.
 * Indian grouping: ₹4,20,00,000 — compact: ₹4.20 Cr, ₹29 L.
 */

const CRORE = 1_00_00_000;
const LAKH = 1_00_000;
const SECONDS_PER_MINUTE = 60;

const inr = new Intl.NumberFormat("en-IN", {
  style: "currency",
  currency: "INR",
  maximumFractionDigits: 0,
});

/** ₹4,20,00,000 */
export function formatINR(amount: number): string {
  return inr.format(amount);
}

/** ₹4.20 Cr / ₹29 L / ₹85,000 — for cards and summaries where space is tight. */
export function formatINRCompact(amount: number): string {
  const absoluteAmount = Math.abs(amount);
  const sign = amount < 0 ? "-" : "";
  if (absoluteAmount >= CRORE) return `${sign}₹${formatUnitAmount(absoluteAmount / CRORE)} Cr`;
  if (absoluteAmount >= LAKH) return `${sign}₹${formatUnitAmount(absoluteAmount / LAKH)} L`;
  return formatINR(amount);
}

// Whole numbers stay whole (₹29 L); fractions always show two places (₹4.20 Cr).
function formatUnitAmount(value: number): string {
  return Number.isInteger(value) ? String(value) : value.toFixed(2);
}

/** 0.6512 -> "65%" (rounded down so a project never shows funded early). */
export function formatPercent(ratio: number): string {
  return `${Math.floor(Math.max(0, ratio) * 100)}%`;
}

/** Splits digits into fixed-size groups: ("9876543210", 5) -> "98765 43210". */
export function groupDigits(digits: string, groupSize: number): string {
  const groups: string[] = [];
  for (let start = 0; start < digits.length; start += groupSize) {
    groups.push(digits.slice(start, start + groupSize));
  }
  return groups.join(" ");
}

/** 75 -> "1:15" — for countdowns. */
export function formatCountdown(totalSeconds: number): string {
  const safeSeconds = Math.max(0, Math.ceil(totalSeconds));
  const minutes = Math.floor(safeSeconds / SECONDS_PER_MINUTE);
  const seconds = safeSeconds % SECONDS_PER_MINUTE;
  return `${minutes}:${String(seconds).padStart(2, "0")}`;
}

/** 300 -> 5 — whole minutes, rounded up so "expires in" never understates. */
export function secondsToMinutes(totalSeconds: number): number {
  return Math.ceil(totalSeconds / SECONDS_PER_MINUTE);
}
