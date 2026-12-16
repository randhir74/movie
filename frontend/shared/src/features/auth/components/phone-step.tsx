"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert } from "lucide-react";
import { Controller, useForm, useWatch } from "react-hook-form";

import { ScreenTopBar } from "@filmxfund/shared/components/layout/screen-top-bar";
import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { PhoneField } from "@filmxfund/shared/components/ui/phone-field";

import { findPhoneCountry, OTP_LENGTH, PHONE_COUNTRIES } from "../constants";
import { phoneContact, type LoginContact } from "../contact";
import { authContent } from "../content";
import { getResendWaitSeconds, getSendOtpErrorMessage, isInvalidContactError } from "../errors";
import { useSendOtp } from "../hooks";
import { phoneFormSchema, type PhoneFormInput, type PhoneFormOutput } from "../schemas";
import { AuthHeading } from "./auth-heading";
import { LegalConsent } from "./legal-consent";
import { LoginHero } from "./login-hero";

const content = authContent.phoneStep;

export interface CodeSentDetails {
  contact: LoginContact;
  /** Unknown when we land here because a code was already sent recently. */
  expiresInSeconds?: number;
  resendInSeconds: number;
}

export interface PhoneStepProps {
  initialNationalNumber: string;
  initialCountryCode: string;
  onCodeSent: (details: CodeSentDetails) => void;
}

/** Step 1: collect the mobile number and request an OTP. */
export function PhoneStep({
  initialNationalNumber,
  initialCountryCode,
  onCodeSent,
}: PhoneStepProps) {
  const sendOtp = useSendOtp();
  const form = useForm<PhoneFormInput, unknown, PhoneFormOutput>({
    resolver: zodResolver(phoneFormSchema),
    defaultValues: { countryCode: initialCountryCode, phone: initialNationalNumber },
  });

  const countryCode = useWatch({ control: form.control, name: "countryCode" });
  const country = findPhoneCountry(countryCode);
  const phoneError = form.formState.errors.phone?.message;
  const requestError =
    sendOtp.error && !isInvalidContactError(sendOtp.error) ? sendOtp.error : null;

  const handleSubmit = form.handleSubmit(({ phone: nationalDigits, countryCode: code }) => {
    const contact = phoneContact(nationalDigits, findPhoneCountry(code));
    sendOtp.mutate(contact.request, {
      onSuccess: (response) =>
        onCodeSent({
          contact,
          expiresInSeconds: response.expires_in,
          resendInSeconds: response.resend_in,
        }),
      onError: (error) => {
        // A code was sent moments ago and is still valid: go straight to entering it.
        const waitSeconds = getResendWaitSeconds(error);
        if (waitSeconds !== undefined) {
          onCodeSent({ contact, resendInSeconds: waitSeconds });
        } else if (isInvalidContactError(error)) {
          form.setError("phone", { message: authContent.validation.phoneNotAccepted });
        }
      },
    });
  });

  return (
    <div className="flex flex-1 flex-col gap-8">
      <div className="flex flex-col gap-4">
        <ScreenTopBar />
        <LoginHero />
      </div>
      <AuthHeading title={authContent.loginTitle} description={content.description} />

      <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-6">
        <Controller
          control={form.control}
          name="phone"
          render={({ field }) => (
            <PhoneField
              label={content.phoneLabel}
              name={field.name}
              value={field.value}
              onValueChange={(digits) => {
                field.onChange(digits);
                if (phoneError) form.clearErrors("phone");
              }}
              onBlur={field.onBlur}
              countries={PHONE_COUNTRIES}
              countryCode={countryCode}
              onCountryChange={(code) => {
                form.setValue("countryCode", code);
                if (phoneError) form.clearErrors("phone");
              }}
              countryLabel={content.countryLabel}
              maxDigits={country.nationalNumberLength}
              digitGroupSize={country.digitGroupSize}
              placeholder={content.phonePlaceholder}
              clearButtonLabel={content.clearPhone}
              error={phoneError}
              autoFocus
            />
          )}
        />

        {requestError && (
          <Notice tone="danger" icon={CircleAlert} role="alert">
            {getSendOtpErrorMessage(requestError)}
          </Notice>
        )}

        <div className="flex flex-col gap-3">
          <Button type="submit" variant="primary" size="lg" block isLoading={sendOtp.isPending}>
            {sendOtp.isPending ? content.submitting : content.submit}
            {!sendOtp.isPending && <ArrowRight aria-hidden />}
          </Button>
          <p className="text-center type-body-s text-fg-subtle">{content.codeNote(OTP_LENGTH)}</p>
        </div>
      </form>

      <LegalConsent />
    </div>
  );
}
