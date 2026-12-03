/** A country whose mobile numbers can sign up. */
export interface PhoneCountry {
  /** ISO 3166 code, e.g. "IN". */
  code: string;
  name: string;
  dialCode: string;
  flag: string;
  /** Digits in a mobile number without the country code. */
  nationalNumberLength: number;
  /** Digits a mobile number may start with. */
  mobileFirstDigits: string;
  /** Shown as "98765 43210". */
  digitGroupSize: number;
}

/**
 * Countries offered in the country picker. Mirrors auth.allowed_phone_regions in
 * backend/config/*.yml (OQ-026); the backend has the final say on every number.
 */
export const PHONE_COUNTRIES: readonly PhoneCountry[] = [
  {
    code: "IN",
    name: "India",
    dialCode: "+91",
    flag: "🇮🇳",
    nationalNumberLength: 10,
    mobileFirstDigits: "6789",
    digitGroupSize: 5,
  },
];

export const DEFAULT_PHONE_COUNTRY = PHONE_COUNTRIES[0];

/** The country with this ISO code; the default country if it isn't offered. */
export function findPhoneCountry(code: string): PhoneCountry {
  return PHONE_COUNTRIES.find((country) => country.code === code) ?? DEFAULT_PHONE_COUNTRY;
}

/** Mirrors config.OTPDigits in the backend. */
export const OTP_LENGTH = 6;
