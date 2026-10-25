"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";

import { REDIRECT_QUERY_PARAM, routes, type Portal } from "@filmxfund/shared/config/routes";
import { getRedirectPathFromLocation, withRedirectParam } from "@filmxfund/shared/lib/navigation";

import { OtpStep } from "./otp-step";
import { PhoneStep, type CodeSentDetails } from "./phone-step";

type LoginStep = { name: "phone" } | ({ name: "verify" } & CodeSentDetails);

export interface LoginFlowProps {
  portal: Portal;
  /** Shown under the form: what happens when the number has no account yet. */
  newUserNotice: string;
  /**
   * Where a new number goes after verifying, before its destination (e.g. the
   * investor's /signup). Without it, new users go straight to their destination.
   */
  newUserPath?: string;
}

/**
 * One flow for login and signup: phone number -> OTP. Afterwards users go back
 * to where they came from (or the dashboard), new numbers via `newUserPath`.
 */
export function LoginFlow({ portal, newUserNotice, newUserPath }: LoginFlowProps) {
  const router = useRouter();
  const [isNavigating, startNavigation] = useTransition();
  const [step, setStep] = useState<LoginStep>({ name: "phone" });
  const [nationalNumber, setNationalNumber] = useState("");

  const handleCodeSent = (details: CodeSentDetails) => {
    setNationalNumber(details.nationalNumber);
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

  if (step.name === "phone") {
    return (
      <PhoneStep
        portal={portal}
        initialNationalNumber={nationalNumber}
        newUserNotice={newUserNotice}
        onCodeSent={handleCodeSent}
      />
    );
  }

  return (
    <OtpStep
      portal={portal}
      nationalNumber={step.nationalNumber}
      expiresInSeconds={step.expiresInSeconds}
      resendInSeconds={step.resendInSeconds}
      isNavigating={isNavigating}
      onChangeNumber={() => setStep({ name: "phone" })}
      onVerified={handleVerified}
    />
  );
}
