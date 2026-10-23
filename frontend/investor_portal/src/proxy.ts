import { NextResponse, type NextRequest } from "next/server";

import { portals, REDIRECT_QUERY_PARAM, routes } from "@/config/routes";

/** Paths that need a session cookie, and which portal's cookie. */
const protectedPaths = [
  { pathPrefix: portals.investor.basePath, cookie: portals.investor.cookie },
  { pathPrefix: portals.partner.basePath, cookie: portals.partner.cookie },
  // Signup completes a profile for a number that has just verified its OTP.
  { pathPrefix: routes.signup, cookie: portals.investor.cookie },
];

/**
 * Optimistic route guard: only checks whether a session cookie exists. It can't
 * tell if the session is still valid — pages confirm that on the server.
 */
export function proxy(request: NextRequest) {
  const { pathname, search } = request.nextUrl;

  const protectedPath = protectedPaths.find(
    ({ pathPrefix }) => pathname === pathPrefix || pathname.startsWith(`${pathPrefix}/`),
  );
  if (protectedPath && !request.cookies.has(protectedPath.cookie)) {
    const loginUrl = new URL(routes.login, request.url);
    loginUrl.searchParams.set(REDIRECT_QUERY_PARAM, pathname + search);
    return NextResponse.redirect(loginUrl);
  }

  return NextResponse.next();
}

// Must be static literals (Next.js reads this at build time). Keep in sync with protectedPaths.
export const config = {
  matcher: ["/investor/:path*", "/partner/:path*", "/signup"],
};
