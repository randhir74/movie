import type { Portal } from "@filmxfund/shared/config/routes";

/** This app is the investor portal: its API segment and session cookie. */
export const PORTAL: Portal = "investor";

/** Investor-only paths. Paths every portal has are in @filmxfund/shared/config/routes. */
export const investorRoutes = {
  signup: "/signup",
  films: "/films",
  film: (slug: string) => `/films/${slug}`,
} as const;
