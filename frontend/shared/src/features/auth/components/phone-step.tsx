"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert, Lock } from "lucide-react";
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
import { phoneContact, type LoginContact } from "../contact";
import { authContent } from "../content";
import { getResendWaitSeconds, getSendOtpErrorMessage, isInvalidContactError } from "../errors";
import { useSendOtp } from "../hooks";
import { phoneFormSchema, type PhoneFormInput, type PhoneFormOutput } from "../schemas";
import { AuthHeading } from "./auth-heading";
import { LoginStepFooter } from "./login-step-footer";

const content = authContent.phoneStep;

export interface CodeSentDetails {
  contact: LoginContact;
  /** Unknown when we land here because a code was already sent recently. */
  expiresInSeconds?: number;
  resendInSeconds: number;
}

export interface PhoneStepProps {
  portal: Portal;
  initialNationalNumber: string;
  /** What happens when the contact has no account yet; differs per portal. */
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
  const requestError =
    sendOtp.error && !isInvalidContactError(sendOtp.error) ? sendOtp.error : null;

  const handleSubmit = form.handleSubmit(({ phone: nationalNumber }) => {
    const contact = phoneContact(nationalNumber);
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
          form.setError("phone", {
            message: authContent.validation.phoneInvalid(MOBILE_NUMBER_LENGTH),
          });
        }
      },
    });
  });

  return (
    <div className="flex flex-col gap-8">
      <AuthHeading title={authContent.loginTitle} description={content.description(OTP_LENGTH)} />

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

      <LoginStepFooter newUserNotice={newUserNotice} />
    </div>
  );
}
