import { z } from "zod";

import { findPhoneCountry, OTP_LENGTH, type PhoneCountry } from "./constants";
import { authContent } from "./content";

const { validation } = authContent;

/**
 * Typed or pasted mobile number -> national digits. Strips formatting, then a
 * leading country code or trunk "0" when the rest is a full number:
 * "+91 98765 43210" and "098765 43210" both become "9876543210".
 */
export function toNationalDigits(input: string, country: PhoneCountry): string {
  const digits = input.replace(/\D/g, "");
  const countryDigits = country.dialCode.replace(/\D/g, "");
  for (const prefix of [countryDigits, "0"]) {
    if (
      digits.startsWith(prefix) &&
      digits.length === prefix.length + country.nationalNumberLength
    ) {
      return digits.slice(prefix.length);
    }
  }
  return digits;
}

/** True if the national digits look like a mobile number of the country. */
export function isValidMobileNumber(nationalDigits: string, country: PhoneCountry): boolean {
  const pattern = new RegExp(
    `^[${country.mobileFirstDigits}]\\d{${country.nationalNumberLength - 1}}$`,
  );
  return pattern.test(nationalDigits);
}

/** { countryCode, phone } -> { countryCode, phone: national digits }. */
export const phoneFormSchema = z
  .object({ countryCode: z.string(), phone: z.string() })
  .transform(({ countryCode, phone }) => ({
    countryCode,
    phone: toNationalDigits(phone, findPhoneCountry(countryCode)),
  }))
  .superRefine(({ countryCode, phone }, context) => {
    const country = findPhoneCountry(countryCode);
    if (!isValidMobileNumber(phone, country)) {
      context.addIssue({
        code: "custom",
        path: ["phone"],
        message: validation.phoneInvalid(country.nationalNumberLength),
      });
    }
  });
export type PhoneFormInput = z.input<typeof phoneFormSchema>;
export type PhoneFormOutput = z.output<typeof phoneFormSchema>;

export const otpSchema = z
  .string()
  .regex(new RegExp(`^\\d{${OTP_LENGTH}}$`), validation.otpIncomplete(OTP_LENGTH));

/** Email -> trimmed, lower-case email (the backend normalizes the same way). */
export const emailSchema = z.string().trim().toLowerCase().pipe(z.email(validation.emailInvalid));

export const emailFormSchema = z.object({ email: emailSchema });
export type EmailFormInput = z.input<typeof emailFormSchema>;
export type EmailFormOutput = z.output<typeof emailFormSchema>;

export const otpFormSchema = z.object({ otp: otpSchema });
export type OtpFormValues = z.infer<typeof otpFormSchema>;

/** National digits -> E.164, which is what the backend stores. */
export function toE164(nationalDigits: string, country: PhoneCountry): string {
  return `${country.dialCode}${nationalDigits}`;
}
