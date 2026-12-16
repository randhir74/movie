/** Paths in the app. Use these instead of string literals. */
export const routes = {
  home: "/",
  login: "/login",
  /** First-login profile setup; completing it submits the creator application. */
  setup: "/setup",
  profile: "/profile",
  editProfile: "/profile/edit",
  /** Upload a new post. */
  upload: "/upload",

  legal: {
    terms: "/terms",
    privacy: "/privacy",
  },
} as const;

/** Where a signed-in user lands after login. */
export const SIGNED_IN_HOME = routes.profile;

/**
 * The session cookie, set HttpOnly by the Go backend (config.SessionCookie in
 * backend/config/constants.go). The frontend only checks that it is present.
 */
export const SESSION_COOKIE = "session_id";

/** Query parameter that carries the page to return to after login. */
export const REDIRECT_QUERY_PARAM = "next";
