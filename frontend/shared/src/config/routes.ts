/** Single source of truth for app paths. Use these instead of string literals. */
export const routes = {
  home: "/",
  films: "/films",
  film: (slug: string) => `/films/${slug}`,

  login: "/login",
  signup: "/signup",

  investor: {
    dashboard: "/investor",
  },
  partner: {
    dashboard: "/partner",
  },

  legal: {
    terms: "/terms",
    privacy: "/privacy",
    riskDisclosure: "/risk-disclosure",
  },
} as const;

/**
 * Each portal has its own session cookie, set HttpOnly by the Go backend
 * (see backend/config/constants.go). The frontend only checks for presence.
 */
export const portals = {
  investor: { basePath: "/investor", cookie: "inv_session_id" },
  partner: { basePath: "/partner", cookie: "ptr_session_id" },
} as const;

export type Portal = keyof typeof portals;

/** Query parameter that carries the page to return to after login. */
export const REDIRECT_QUERY_PARAM = "next";
