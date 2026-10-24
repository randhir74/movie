"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert, Info, Lock } from "lucide-react";
import { Controller, useForm, useWatch } from "react-hook-form";

import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { PhoneField } from "@filmxfund/shared/components/ui/phone-field";
import type { Portal } from "@filmxfund/shared/config/routes";
import { cn } from "@filmxfund/shared/lib/utils";

import {
  COUNTRY_DIALING_CODE,
  COUNTRY_FLAG,
  MOBILE_NUMBER_GROUP_SIZE,
  MOBILE_NUMBER_LENGTH,
  OTP_LENGTH,
} from "../constants";
import { authContent } from "../content";
import { getResendWaitSeconds, getSendOtpErrorMessage, isInvalidPhoneError } from "../errors";
import { useSendOtp } from "../hooks";
import { phoneFormSchema, toE164, type PhoneFormInput, type PhoneFormOutput } from "../schemas";
import { AuthHeading } from "./auth-heading";
import { TermsAndPrivacyLinks } from "./legal-links";

const content = authContent.phoneStep;

export interface CodeSentDetails {
  nationalNumber: string;
  /** Unknown when we land here because a code was already sent recently. */
  expiresInSeconds?: number;
  resendInSeconds: number;
}

export interface PhoneStepProps {
  portal: Portal;
  initialNationalNumber: string;
  /** What happens when the number has no account yet; differs per portal. */
  newUserNotice: string;
  onCodeSent: (details: CodeSentDetails) => void;
}

/** Step 1: collect the mobile number and request an OTP. */
export function PhoneStep({
  portal,
  initialNationalNumber,
  newUserNotice,
  onCodeSent,
}: PhoneStepProps) {
  const sendOtp = useSendOtp(portal);
  const form = useForm<PhoneFormInput, unknown, PhoneFormOutput>({
    resolver: zodResolver(phoneFormSchema),
    defaultValues: { phone: initialNationalNumber },
  });

  const enteredDigitCount = useWatch({ control: form.control, name: "phone" }).length;
  const phoneError = form.formState.errors.phone?.message;
  const isPartiallyEntered = enteredDigitCount > 0 && enteredDigitCount < MOBILE_NUMBER_LENGTH;
  const requestError = sendOtp.error && !isInvalidPhoneError(sendOtp.error) ? sendOtp.error : null;

  const handleSubmit = form.handleSubmit(({ phone: nationalNumber }) => {
    sendOtp.mutate(toE164(nationalNumber), {
      onSuccess: (response) =>
        onCodeSent({
          nationalNumber,
          expiresInSeconds: response.expires_in,
          resendInSeconds: response.resend_in,
        }),
      onError: (error) => {
        // A code was sent moments ago and is still valid: go straight to entering it.
        const waitSeconds = getResendWaitSeconds(error);
        if (waitSeconds !== undefined) {
          onCodeSent({ nationalNumber, resendInSeconds: waitSeconds });
        } else if (isInvalidPhoneError(error)) {
          form.setError("phone", {
            message: authContent.validation.phoneInvalid(MOBILE_NUMBER_LENGTH),
          });
        }
      },
    });
  });

  return (
    <div className="flex flex-col gap-8">
      <AuthHeading title={content.title} description={content.description(OTP_LENGTH)} />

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
              dialingCode={COUNTRY_DIALING_CODE}
              countryFlag={COUNTRY_FLAG}
              maxDigits={MOBILE_NUMBER_LENGTH}
              digitGroupSize={MOBILE_NUMBER_GROUP_SIZE}
              clearButtonLabel={content.clearPhone}
              hint={content.phoneHint}
              hintIcon={Lock}
              error={phoneError}
              autoFocus
              labelAside={
                isPartiallyEntered && (
                  <span
                    className={cn("type-label-s", phoneError ? "text-danger-fg" : "text-fg-subtle")}
                  >
                    {content.digitCount(enteredDigitCount, MOBILE_NUMBER_LENGTH)}
                  </span>
                )
              }
            />
          )}
        />

        {requestError && (
          <Notice tone="danger" icon={CircleAlert} role="alert">
            {getSendOtpErrorMessage(requestError)}
          </Notice>
        )}

        <Button type="submit" variant="primary" size="lg" block isLoading={sendOtp.isPending}>
          {sendOtp.isPending ? content.submitting : content.submit}
          {!sendOtp.isPending && <ArrowRight aria-hidden />}
        </Button>
      </form>

      <Notice icon={Info}>{newUserNotice}</Notice>

      <p className="text-center type-body-s text-fg-subtle">
        {authContent.legalConsent.beforeLinks}
        <TermsAndPrivacyLinks />
        {authContent.legalConsent.afterLinks}
      </p>
    </div>
  );
}
