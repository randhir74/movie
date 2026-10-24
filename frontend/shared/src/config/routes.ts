/**
 * Paths every portal app has. Use these instead of string literals; app-only
 * paths (e.g. the investor's /signup) live in that app's src/config/routes.ts.
 */
export const routes = {
  home: "/",
  login: "/login",
  dashboard: "/dashboard",

  legal: {
    terms: "/terms",
    privacy: "/privacy",
    riskDisclosure: "/risk-disclosure",
  },
} as const;

/**
 * Each portal is its own app with its own session cookie, set HttpOnly by the
 * Go backend (see backend/config/constants.go). The frontend only checks for
 * presence. The key is also the portal's segment in the API: /api/{portal}/…
 */
export const portals = {
  investor: { cookie: "inv_session_id" },
  partner: { cookie: "ptr_session_id" },
} as const;

export type Portal = keyof typeof portals;

/** Query parameter that carries the page to return to after login. */
export const REDIRECT_QUERY_PARAM = "next";
