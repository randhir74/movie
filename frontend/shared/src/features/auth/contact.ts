import type { PhoneCountry } from "./constants";
import { formatMobileNumber } from "./format";
import { toE164 } from "./schemas";
import type { LoginContactType, OtpContact } from "./types";

/** A phone number or email the user entered, in the shapes the login screens need. */
export interface LoginContact {
  type: LoginContactType;
  /** What the user typed, after validation; restored when they go back to edit it. */
  enteredValue: string;
  /** ISO code of the phone number's country; empty for an email. */
  countryCode: string;
  /** Sent to the backend with every OTP request. */
  request: OtpContact;
  /** Shown in "We sent a code to …". */
  displayValue: string;
}

/** National digits of a mobile number -> contact. */
export function phoneContact(nationalDigits: string, country: PhoneCountry): LoginContact {
  return {
    type: "phone",
    enteredValue: nationalDigits,
    countryCode: country.code,
    request: { phone_number: toE164(nationalDigits, country) },
    displayValue: formatMobileNumber(nationalDigits, country),
  };
}

/** Normalized email -> contact. */
export function emailContact(email: string): LoginContact {
  return {
    type: "email",
    enteredValue: email,
    countryCode: "",
    request: { email },
    displayValue: email,
  };
}
