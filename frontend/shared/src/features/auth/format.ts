import { groupDigits } from "@filmxfund/shared/lib/format";

import { COUNTRY_DIALING_CODE, MOBILE_NUMBER_GROUP_SIZE } from "./constants";

/** "9876543210" -> "+91 98765 43210" */
export function formatMobileNumber(nationalNumber: string): string {
  return `${COUNTRY_DIALING_CODE} ${groupDigits(nationalNumber, MOBILE_NUMBER_GROUP_SIZE)}`;
}
