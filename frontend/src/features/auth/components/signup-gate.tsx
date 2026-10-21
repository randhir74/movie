import { redirect } from "next/navigation";

import { routes } from "@/config/routes";

import { AUTH_PORTAL } from "../constants";
import { getSession, hasCompletedProfile } from "../session";
import { SignupForm } from "./signup-form";

/**
 * Signup is only for a number that has verified its OTP and has no profile yet.
 * Request-time: render inside <Suspense>.
 */
export async function SignupGate() {
  const me = await getSession(AUTH_PORTAL);
  if (!me) redirect(routes.login);
  if (hasCompletedProfile(me)) redirect(routes[AUTH_PORTAL].dashboard);
  return <SignupForm phoneNumber={me.phone_number} />;
}
