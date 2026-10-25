import { redirect } from "next/navigation";

import { routes } from "@filmxfund/shared/config/routes";
import { getSession } from "@filmxfund/shared/features/auth/session";

import { PORTAL } from "@/config/portal";

import { hasCompletedProfile } from "../profile";
import { SignupForm } from "./signup-form";

/**
 * Signup is only for a number that has verified its OTP and has no profile yet.
 * Request-time: render inside <Suspense>.
 */
export async function SignupGate() {
  const me = await getSession(PORTAL);
  if (!me) redirect(routes.login);
  if (hasCompletedProfile(me)) redirect(routes.dashboard);
  return <SignupForm phoneNumber={me.phone_number} />;
}
