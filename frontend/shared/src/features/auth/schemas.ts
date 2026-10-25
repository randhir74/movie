import { z } from "zod";

import {
  COUNTRY_DIALING_CODE,
  MOBILE_NUMBER_FIRST_DIGITS,
  MOBILE_NUMBER_LENGTH,
  OTP_LENGTH,
} from "./constants";
import { authContent } from "./content";

const { validation } = authContent;

const nationalNumberPattern = new RegExp(
  `^[${MOBILE_NUMBER_FIRST_DIGITS}]\\d{${MOBILE_NUMBER_LENGTH - 1}}$`,
);
// Accepts pasted numbers with a country code or trunk prefix: +91 98765 43210, 098765 43210.
const countryCodeDigits = COUNTRY_DIALING_CODE.replace(/\D/g, "");
const leadingPrefixPattern = new RegExp(
  `^(?:${countryCodeDigits}|0)(?=\\d{${MOBILE_NUMBER_LENGTH}}$)`,
);

/** Mobile number -> 10-digit national number. */
export const phoneSchema = z
  .string()
  .transform((input) => input.replace(/\D/g, "").replace(leadingPrefixPattern, ""))
  .pipe(z.string().regex(nationalNumberPattern, validation.phoneInvalid(MOBILE_NUMBER_LENGTH)));

export const otpSchema = z
  .string()
  .regex(new RegExp(`^\\d{${OTP_LENGTH}}$`), validation.otpIncomplete(OTP_LENGTH));

/** Email -> trimmed, lower-case email (the backend normalizes the same way). */
export const emailSchema = z.string().trim().toLowerCase().pipe(z.email(validation.emailInvalid));

export const phoneFormSchema = z.object({ phone: phoneSchema });
export type PhoneFormInput = z.input<typeof phoneFormSchema>;
export type PhoneFormOutput = z.output<typeof phoneFormSchema>;

export const emailFormSchema = z.object({ email: emailSchema });
export type EmailFormInput = z.input<typeof emailFormSchema>;
export type EmailFormOutput = z.output<typeof emailFormSchema>;

export const otpFormSchema = z.object({ otp: otpSchema });
export type OtpFormValues = z.infer<typeof otpFormSchema>;

/** 10-digit national number -> E.164, which is what the backend stores. */
export function toE164(nationalNumber: string): string {
  return `${COUNTRY_DIALING_CODE}${nationalNumber}`;
}

/** E.164 -> national number, or the input unchanged if it isn't an Indian number. */
export function toNationalNumber(e164: string): string {
  return e164.startsWith(COUNTRY_DIALING_CODE) ? e164.slice(COUNTRY_DIALING_CODE.length) : e164;
}
