"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";

import { REDIRECT_QUERY_PARAM, SIGNED_IN_HOME } from "@filmxfund/shared/config/routes";
import { getRedirectPathFromLocation, withRedirectParam } from "@filmxfund/shared/lib/navigation";

import { DEFAULT_PHONE_COUNTRY } from "../constants";
import type { LoginContact } from "../contact";
import type { LoginContactType } from "../types";
import { EmailStep } from "./email-step";
import { OtpStep } from "./otp-step";
import { PhoneStep, type CodeSentDetails } from "./phone-step";

type LoginStep = { name: "contact" } | ({ name: "verify" } & CodeSentDetails);

export interface LoginFlowProps {
  /** Which contact the login screen asks for. */
  contactType: LoginContactType;
  /**
   * Where a new user goes after verifying, before their destination (profile
   * setup). Without it, new users go straight to their destination.
   */
  newUserPath?: string;
}

/**
 * One flow for login and signup: phone number or email -> OTP. Afterwards users
 * go back to where they came from (or their profile), new users via `newUserPath`.
 */
export function LoginFlow({ contactType, newUserPath }: LoginFlowProps) {
  const router = useRouter();
  const [isNavigating, startNavigation] = useTransition();
  const [step, setStep] = useState<LoginStep>({ name: "contact" });
  const [lastContact, setLastContact] = useState<LoginContact | null>(null);

  const handleCodeSent = (details: CodeSentDetails) => {
    setLastContact(details.contact);
    setStep({ name: "verify", ...details });
  };

  const handleVerified = (isNewUser: boolean) => {
    const destination = getRedirectPathFromLocation(REDIRECT_QUERY_PARAM, SIGNED_IN_HOME);
    const nextPath =
      isNewUser && newUserPath
        ? withRedirectParam(newUserPath, REDIRECT_QUERY_PARAM, destination)
        : destination;
    startNavigation(() => router.replace(nextPath));
  };

  if (step.name === "contact") {
    return contactType === "email" ? (
      <EmailStep initialEmail={lastContact?.enteredValue ?? ""} onCodeSent={handleCodeSent} />
    ) : (
      <PhoneStep
        initialNationalNumber={lastContact?.enteredValue ?? ""}
        initialCountryCode={lastContact?.countryCode || DEFAULT_PHONE_COUNTRY.code}
        onCodeSent={handleCodeSent}
      />
    );
  }

  return (
    <OtpStep
      contact={step.contact}
      expiresInSeconds={step.expiresInSeconds}
      resendInSeconds={step.resendInSeconds}
      isNavigating={isNavigating}
      onChangeContact={() => setStep({ name: "contact" })}
      onVerified={handleVerified}
    />
  );
}
