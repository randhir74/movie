import type { Portal } from "@filmxfund/shared/config/routes";
import type { LoginContactType } from "@filmxfund/shared/features/auth/types";

/** This app is the investor portal: its API segment and session cookie. */
export const PORTAL: Portal = "investor";

/** Investors log in and sign up by mobile number. */
export const LOGIN_CONTACT_TYPE: LoginContactType = "phone";

/** Investor-only paths. Paths every portal has are in @filmxfund/shared/config/routes. */
export const investorRoutes = {
  signup: "/signup",
  films: "/films",
  film: (slug: string) => `/films/${slug}`,
} as const;
