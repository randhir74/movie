import type { Portal } from "@filmxfund/shared/config/routes";
import type { LoginContactType } from "@filmxfund/shared/features/auth/types";

/** This app is the partner (filmmaker) portal: its API segment and session cookie. */
export const PORTAL: Portal = "partner";

/** Partners log in and sign up by email only; the email domain is how we verify the organization. */
export const LOGIN_CONTACT_TYPE: LoginContactType = "email";

/** Partner-only paths. Paths every portal has are in @filmxfund/shared/config/routes. */
export const partnerRoutes = {
  /** Organization details; new partners land here after their first login. */
  organizationSetup: "/onboarding",
} as const;
