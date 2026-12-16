"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert } from "lucide-react";
import { useForm } from "react-hook-form";

import { ScreenTopBar } from "@filmxfund/shared/components/layout/screen-top-bar";
import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { TextField } from "@filmxfund/shared/components/ui/text-field";

import { OTP_LENGTH } from "../constants";
import { emailContact } from "../contact";
import { authContent } from "../content";
import { getResendWaitSeconds, getSendOtpErrorMessage, isInvalidContactError } from "../errors";
import { useSendOtp } from "../hooks";
import { emailFormSchema, type EmailFormInput, type EmailFormOutput } from "../schemas";
import { AuthHeading } from "./auth-heading";
import { LegalConsent } from "./legal-consent";
import { LoginHero } from "./login-hero";
import type { CodeSentDetails } from "./phone-step";

const content = authContent.emailStep;

export interface EmailStepProps {
  initialEmail: string;
  onCodeSent: (details: CodeSentDetails) => void;
}

/** Step 1 for email logins: collect the email and request an OTP. */
export function EmailStep({ initialEmail, onCodeSent }: EmailStepProps) {
  const sendOtp = useSendOtp();
  const form = useForm<EmailFormInput, unknown, EmailFormOutput>({
    resolver: zodResolver(emailFormSchema),
    defaultValues: { email: initialEmail },
  });

  const requestError =
    sendOtp.error && !isInvalidContactError(sendOtp.error) ? sendOtp.error : null;

  const handleSubmit = form.handleSubmit(({ email }) => {
    const contact = emailContact(email);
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
          form.setError("email", { message: authContent.validation.emailInvalid });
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
        <TextField
          label={content.emailLabel}
          type="email"
          autoComplete="email"
          placeholder={content.emailPlaceholder}
          error={form.formState.errors.email?.message}
          autoFocus
          {...form.register("email")}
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
