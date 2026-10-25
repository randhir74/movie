"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert } from "lucide-react";
import { useForm } from "react-hook-form";

import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { TextField } from "@filmxfund/shared/components/ui/text-field";
import type { Portal } from "@filmxfund/shared/config/routes";

import { OTP_LENGTH } from "../constants";
import { emailContact } from "../contact";
import { authContent } from "../content";
import { getResendWaitSeconds, getSendOtpErrorMessage, isInvalidContactError } from "../errors";
import { useSendOtp } from "../hooks";
import { emailFormSchema, type EmailFormInput, type EmailFormOutput } from "../schemas";
import { AuthHeading } from "./auth-heading";
import { LoginStepFooter } from "./login-step-footer";
import type { CodeSentDetails } from "./phone-step";

const content = authContent.emailStep;

export interface EmailStepProps {
  portal: Portal;
  initialEmail: string;
  /** What happens when the email has no account yet; differs per portal. */
  newUserNotice: string;
  onCodeSent: (details: CodeSentDetails) => void;
}

/** Step 1 for email logins: collect the email and request an OTP. */
export function EmailStep({ portal, initialEmail, newUserNotice, onCodeSent }: EmailStepProps) {
  const sendOtp = useSendOtp(portal);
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
    <div className="flex flex-col gap-8">
      <AuthHeading title={authContent.loginTitle} description={content.description(OTP_LENGTH)} />

      <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-6">
        <TextField
          label={content.emailLabel}
          type="email"
          autoComplete="email"
          inputMode="email"
          placeholder={content.emailPlaceholder}
          hint={content.emailHint}
          error={form.formState.errors.email?.message}
          autoFocus
          {...form.register("email")}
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
