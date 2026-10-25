"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowLeft, ArrowRight, CircleAlert, CircleCheck, Clock } from "lucide-react";
import { useId, useState } from "react";
import { Controller, useForm } from "react-hook-form";

import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { OtpInput } from "@filmxfund/shared/components/ui/otp-input";
import type { Portal } from "@filmxfund/shared/config/routes";
import { formatCountdown, secondsToMinutes } from "@filmxfund/shared/lib/format";
import { useCountdown } from "@filmxfund/shared/lib/hooks/use-countdown";

import { OTP_LENGTH } from "../constants";
import { authContent } from "../content";
import { getResendWaitSeconds, getSendOtpErrorMessage, getVerifyOtpErrorMessage } from "../errors";
import { formatMobileNumber } from "../format";
import { useSendOtp, useVerifyOtp } from "../hooks";
import { otpFormSchema, toE164, type OtpFormValues } from "../schemas";
import { AuthHeading } from "./auth-heading";

const content = authContent.otpStep;

export interface OtpStepProps {
  portal: Portal;
  nationalNumber: string;
  expiresInSeconds?: number;
  resendInSeconds: number;
  /** True while navigating away after a successful verification. */
  isNavigating: boolean;
  onChangeNumber: () => void;
  onVerified: (isNewUser: boolean) => void;
}

/** Step 2: enter the one-time code, with resend once the cooldown ends. */
export function OtpStep({
  portal,
  nationalNumber,
  expiresInSeconds,
  resendInSeconds,
  isNavigating,
  onChangeNumber,
  onVerified,
}: OtpStepProps) {
  const verifyOtp = useVerifyOtp(portal);
  const resendOtp = useSendOtp(portal);
  const resendCountdown = useCountdown(resendInSeconds);
  const [codeExpiresInSeconds, setCodeExpiresInSeconds] = useState(expiresInSeconds);
  const errorMessageId = useId();

  const form = useForm<OtpFormValues>({
    resolver: zodResolver(otpFormSchema),
    defaultValues: { otp: "" },
  });

  const phoneNumber = toE164(nationalNumber);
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
      { phone_number: phoneNumber, otp },
      { onSuccess: (response) => onVerified(response.is_new_user) },
    );
  });

  const handleResend = () => {
    clearFeedback();
    resendOtp.mutate(phoneNumber, {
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
    <div className="flex flex-col gap-8">
      <Button variant="ghost" size="sm" onClick={onChangeNumber} className="-ml-3 self-start">
        <ArrowLeft aria-hidden />
        {content.changeNumber}
      </Button>

      <AuthHeading
        title={content.title}
        description={
          <>
            {content.sentToPrefix(OTP_LENGTH)}
            <strong className="font-semibold text-fg">{formatMobileNumber(nationalNumber)}</strong>
            {content.sentToSuffix}
            {codeExpiresInSeconds !== undefined &&
              content.expiresIn(secondsToMinutes(codeExpiresInSeconds))}
          </>
        }
      />

      <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-6">
        <div className="flex flex-col gap-3">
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
        </div>

        <Button
          type="submit"
          variant="primary"
          size="lg"
          block
          isLoading={verifyOtp.isPending || isNavigating}
        >
          {verifyOtp.isPending ? content.submitting : content.submit}
          {!verifyOtp.isPending && !isNavigating && <ArrowRight aria-hidden />}
        </Button>
      </form>

      <div className="flex items-center justify-between gap-4 type-body-s">
        <span className="text-fg-subtle">{content.noCodePrompt}</span>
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
          <span className="flex items-center gap-2 text-fg-muted tabular-nums" aria-live="polite">
            <Clock aria-hidden className="size-4" />
            {content.resendIn(formatCountdown(resendCountdown.secondsRemaining))}
          </span>
        )}
      </div>
    </div>
  );
}
