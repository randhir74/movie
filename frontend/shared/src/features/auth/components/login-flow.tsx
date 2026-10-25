"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";

import { REDIRECT_QUERY_PARAM, routes, type Portal } from "@filmxfund/shared/config/routes";
import { getRedirectPathFromLocation, withRedirectParam } from "@filmxfund/shared/lib/navigation";

import type { LoginContactType } from "../types";
import { EmailStep } from "./email-step";
import { OtpStep } from "./otp-step";
import { PhoneStep, type CodeSentDetails } from "./phone-step";

type LoginStep = { name: "contact" } | ({ name: "verify" } & CodeSentDetails);

export interface LoginFlowProps {
  portal: Portal;
  /** How this portal's users log in: the investor portal by phone, the partner portal by email. */
  contactType: LoginContactType;
  /** Shown under the form: what happens when the contact has no account yet. */
  newUserNotice: string;
  /**
   * Where a new user goes after verifying, before their destination (e.g. the
   * investor's /signup). Without it, new users go straight to their destination.
   */
  newUserPath?: string;
}

/**
 * One flow for login and signup: phone number or email -> OTP. Afterwards users
 * go back to where they came from (or the dashboard), new users via `newUserPath`.
 */
export function LoginFlow({ portal, contactType, newUserNotice, newUserPath }: LoginFlowProps) {
  const router = useRouter();
  const [isNavigating, startNavigation] = useTransition();
  const [step, setStep] = useState<LoginStep>({ name: "contact" });
  const [enteredValue, setEnteredValue] = useState("");

  const handleCodeSent = (details: CodeSentDetails) => {
    setEnteredValue(details.contact.enteredValue);
    setStep({ name: "verify", ...details });
  };

  const handleVerified = (isNewUser: boolean) => {
    const destination = getRedirectPathFromLocation(REDIRECT_QUERY_PARAM, routes.dashboard);
    const nextPath =
      isNewUser && newUserPath
        ? withRedirectParam(newUserPath, REDIRECT_QUERY_PARAM, destination)
        : destination;
    startNavigation(() => router.replace(nextPath));
  };

  if (step.name === "contact") {
    return contactType === "email" ? (
      <EmailStep
        portal={portal}
        initialEmail={enteredValue}
        newUserNotice={newUserNotice}
        onCodeSent={handleCodeSent}
      />
    ) : (
      <PhoneStep
        portal={portal}
        initialNationalNumber={enteredValue}
        newUserNotice={newUserNotice}
        onCodeSent={handleCodeSent}
      />
    );
  }

  return (
    <OtpStep
      portal={portal}
      contact={step.contact}
      expiresInSeconds={step.expiresInSeconds}
      resendInSeconds={step.resendInSeconds}
      isNavigating={isNavigating}
      onChangeContact={() => setStep({ name: "contact" })}
      onVerified={handleVerified}
    />
  );
}
