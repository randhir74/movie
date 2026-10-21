"use client";

import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";

import { REDIRECT_QUERY_PARAM, routes } from "@/config/routes";
import { getRedirectPathFromLocation, withRedirectParam } from "@/lib/navigation";

import { AUTH_PORTAL } from "../constants";
import { OtpStep } from "./otp-step";
import { PhoneStep, type CodeSentDetails } from "./phone-step";

type LoginStep = { name: "phone" } | ({ name: "verify" } & CodeSentDetails);

/**
 * One flow for login and signup: phone number -> OTP. Afterwards, existing users
 * go back to where they came from; new numbers go on to create their account.
 */
export function LoginFlow() {
  const router = useRouter();
  const [isNavigating, startNavigation] = useTransition();
  const [step, setStep] = useState<LoginStep>({ name: "phone" });
  const [nationalNumber, setNationalNumber] = useState("");

  const handleCodeSent = (details: CodeSentDetails) => {
    setNationalNumber(details.nationalNumber);
    setStep({ name: "verify", ...details });
  };

  const handleVerified = (isNewUser: boolean) => {
    const destination = getRedirectPathFromLocation(
      REDIRECT_QUERY_PARAM,
      routes[AUTH_PORTAL].dashboard,
    );
    const nextPath = isNewUser
      ? withRedirectParam(routes.signup, REDIRECT_QUERY_PARAM, destination)
      : destination;
    startNavigation(() => router.replace(nextPath));
  };

  if (step.name === "phone") {
    return <PhoneStep initialNationalNumber={nationalNumber} onCodeSent={handleCodeSent} />;
  }

  return (
    <OtpStep
      nationalNumber={step.nationalNumber}
      expiresInSeconds={step.expiresInSeconds}
      resendInSeconds={step.resendInSeconds}
      isNavigating={isNavigating}
      onChangeNumber={() => setStep({ name: "phone" })}
      onVerified={handleVerified}
    />
  );
}
