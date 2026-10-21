import { z } from "zod";

import {
  ACCOUNT_INTENTS,
  COUNTRY_DIALING_CODE,
  EMAIL_MAX_LENGTH,
  MOBILE_NUMBER_FIRST_DIGITS,
  MOBILE_NUMBER_LENGTH,
  NAME_MAX_LENGTH,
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

export const phoneFormSchema = z.object({ phone: phoneSchema });
export type PhoneFormInput = z.input<typeof phoneFormSchema>;
export type PhoneFormOutput = z.output<typeof phoneFormSchema>;

export const otpFormSchema = z.object({ otp: otpSchema });
export type OtpFormValues = z.infer<typeof otpFormSchema>;

const nameSchema = (requiredMessage: string) =>
  z
    .string()
    .trim()
    .min(1, requiredMessage)
    .max(NAME_MAX_LENGTH, validation.nameTooLong(NAME_MAX_LENGTH));

export const signupFormSchema = z.object({
  firstName: nameSchema(validation.firstNameRequired),
  lastName: nameSchema(validation.lastNameRequired),
  email: z.union([
    z.literal(""),
    z.email(validation.emailInvalid).max(EMAIL_MAX_LENGTH, validation.emailInvalid),
  ]),
  intents: z.array(z.enum(ACCOUNT_INTENTS)).min(1, validation.intentRequired),
  hasAcceptedTerms: z.boolean().refine((accepted) => accepted, validation.consentRequired),
});
export type SignupFormValues = z.infer<typeof signupFormSchema>;

/** 10-digit national number -> E.164, which is what the backend stores. */
export function toE164(nationalNumber: string): string {
  return `${COUNTRY_DIALING_CODE}${nationalNumber}`;
}

/** E.164 -> national number, or the input unchanged if it isn't an Indian number. */
export function toNationalNumber(e164: string): string {
  return e164.startsWith(COUNTRY_DIALING_CODE) ? e164.slice(COUNTRY_DIALING_CODE.length) : e164;
}
