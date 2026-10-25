import { formatMobileNumber } from "./format";
import { toE164 } from "./schemas";
import type { LoginContactType, OtpContact } from "./types";

/** A phone number or email the user entered, in the shapes the login screens need. */
export interface LoginContact {
  type: LoginContactType;
  /** What the user typed, after validation; restored when they go back to edit it. */
  enteredValue: string;
  /** Sent to the backend with every OTP request. */
  request: OtpContact;
  /** Shown in "We sent a code to …". */
  displayValue: string;
}

/** 10-digit national number -> contact. */
export function phoneContact(nationalNumber: string): LoginContact {
  return {
    type: "phone",
    enteredValue: nationalNumber,
    request: { phone_number: toE164(nationalNumber) },
    displayValue: formatMobileNumber(nationalNumber),
  };
}

/** Normalized email -> contact. */
export function emailContact(email: string): LoginContact {
  return { type: "email", enteredValue: email, request: { email }, displayValue: email };
}
