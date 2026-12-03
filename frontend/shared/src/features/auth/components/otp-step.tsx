"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { CircleAlert, CircleCheck, Clock } from "lucide-react";
import { useId, useState } from "react";
import { Controller, useForm } from "react-hook-form";

import { ScreenTopBar } from "@filmxfund/shared/components/layout/screen-top-bar";
import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { OtpInput } from "@filmxfund/shared/components/ui/otp-input";
import { formatCountdown, secondsToMinutes } from "@filmxfund/shared/lib/format";
import { useCountdown } from "@filmxfund/shared/lib/hooks/use-countdown";

import { OTP_LENGTH } from "../constants";
import type { LoginContact } from "../contact";
import { authContent } from "../content";
import { getResendWaitSeconds, getSendOtpErrorMessage, getVerifyOtpErrorMessage } from "../errors";
import { useSendOtp, useVerifyOtp } from "../hooks";
import { otpFormSchema, type OtpFormValues } from "../schemas";

const content = authContent.otpStep;

export interface OtpStepProps {
  contact: LoginContact;
  expiresInSeconds?: number;
  resendInSeconds: number;
  /** True while navigating away after a successful verification. */
  isNavigating: boolean;
  onChangeContact: () => void;
  onVerified: (isNewUser: boolean) => void;
}

/** Step 2: enter the one-time code, with resend once the cooldown ends. */
export function OtpStep({
  contact,
  expiresInSeconds,
  resendInSeconds,
  isNavigating,
  onChangeContact,
  onVerified,
}: OtpStepProps) {
  const verifyOtp = useVerifyOtp();
  const resendOtp = useSendOtp();
  const resendCountdown = useCountdown(resendInSeconds);
  const [codeExpiresInSeconds, setCodeExpiresInSeconds] = useState(expiresInSeconds);
  const errorMessageId = useId();

  const form = useForm<OtpFormValues>({
    resolver: zodResolver(otpFormSchema),
    defaultValues: { otp: "" },
  });

  const resendErrorMessage =
    resendOtp.error && getResendWaitSeconds(resendOtp.error) === undefined
      ? getSendOtpErrorMessage(resendOtp.error)
      : undefined;
  const errorMessage =
    form.formState.errors.otp?.message ??
    (verifyOtp.error ? getVerifyOtpErrorMessage(verifyOtp.error) : undefined) ??
    resendErrorMessage;

  const clearFeedback = () => {
    form.clearErrors("otp");
    verifyOtp.reset();
    resendOtp.reset();
  };

  const handleSubmit = form.handleSubmit(({ otp }) => {
    verifyOtp.mutate(
      { ...contact.request, otp },
      { onSuccess: (response) => onVerified(response.is_new_user) },
    );
  });

  const handleResend = () => {
    clearFeedback();
    resendOtp.mutate(contact.request, {
      onSuccess: (response) => {
        resendCountdown.restart(response.resend_in);
        setCodeExpiresInSeconds(response.expires_in);
        form.reset({ otp: "" });
      },
      onError: (error) => {
        const waitSeconds = getResendWaitSeconds(error);
        if (waitSeconds !== undefined) resendCountdown.restart(waitSeconds);
      },
    });
  };

  return (
    <div className="flex flex-1 flex-col gap-8">
      <ScreenTopBar onBack={onChangeContact} backLabel={content.back} />

      <header className="flex flex-col gap-2">
        <h1 className="type-h1 text-fg">{content.title}</h1>
        <p className="flex flex-wrap items-center gap-x-2 type-body text-fg-muted">
          {content.sentTo(contact.displayValue)}
          <span aria-hidden className="text-fg-subtle">
            ·
          </span>
          <button
            type="button"
            onClick={onChangeContact}
            className="underline underline-offset-4 transition-colors hover:text-fg"
          >
            {content.changeContact[contact.type]}
          </button>
        </p>
      </header>

      <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-6">
        <div className="flex flex-col gap-4">
          <Controller
            control={form.control}
            name="otp"
            render={({ field }) => (
              <OtpInput
                length={OTP_LENGTH}
                value={field.value}
                onChange={(code) => {
                  field.onChange(code);
                  if (errorMessage) clearFeedback();
                }}
                getDigitLabel={content.digitLabel}
                isInvalid={Boolean(errorMessage)}
                isDisabled={verifyOtp.isPending || isNavigating}
                describedBy={errorMessage ? errorMessageId : undefined}
                shouldAutoFocus
              />
            )}
          />

          {errorMessage && (
            <Notice id={errorMessageId} tone="danger" icon={CircleAlert} role="alert">
              {errorMessage}
            </Notice>
          )}
          {resendOtp.isSuccess && (
            <Notice tone="positive" icon={CircleCheck} role="status">
              {content.codeResent}
            </Notice>
          )}

          <div className="flex justify-center type-body-s">
            {resendCountdown.isFinished ? (
              <button
                type="button"
                onClick={handleResend}
                disabled={resendOtp.isPending}
                className="link type-label disabled:text-fg-subtle"
              >
                {resendOtp.isPending ? content.resending : content.resend}
              </button>
            ) : (
              <span
                className="flex items-center gap-2 text-fg-subtle tabular-nums"
                aria-live="polite"
              >
                <Clock aria-hidden className="size-4" />
                {content.resendIn(formatCountdown(resendCountdown.secondsRemaining))}
              </span>
            )}
          </div>
        </div>

        <div className="flex flex-col gap-3">
          <Button
            type="submit"
            variant="primary"
            size="lg"
            block
            isLoading={verifyOtp.isPending || isNavigating}
          >
            {verifyOtp.isPending ? content.submitting : content.submit}
          </Button>
          {codeExpiresInSeconds !== undefined && (
            <p className="text-center type-body-s text-fg-subtle">
              {content.expiresIn(secondsToMinutes(codeExpiresInSeconds))}
            </p>
          )}
        </div>
      </form>
    </div>
  );
}
