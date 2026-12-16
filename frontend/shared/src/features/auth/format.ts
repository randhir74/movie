import { groupDigits } from "@filmxfund/shared/lib/format";

import type { PhoneCountry } from "./constants";

/** ("9876543210", India) -> "+91 98765 43210" */
export function formatMobileNumber(nationalDigits: string, country: PhoneCountry): string {
  return `${country.dialCode} ${groupDigits(nationalDigits, country.digitGroupSize)}`;
}
