import { NextResponse, type NextRequest } from "next/server";

import {
  portals,
  REDIRECT_QUERY_PARAM,
  routes,
  type Portal,
} from "@filmxfund/shared/config/routes";

/**
 * Optimistic route guard for an app's proxy.ts: sends a visitor without the
 * portal's session cookie on a protected path to login, remembering where they
 * were going. It can't tell if the session is still valid — pages confirm that
 * on the server (SessionGate).
 */
export function redirectSignedOutVisitor(
  request: NextRequest,
  portal: Portal,
  protectedPaths: readonly string[],
): NextResponse {
  const { pathname, search } = request.nextUrl;
  const isProtected = protectedPaths.some(
    (protectedPath) => pathname === protectedPath || pathname.startsWith(`${protectedPath}/`),
  );
  if (!isProtected || request.cookies.has(portals[portal].cookie)) return NextResponse.next();

  const loginUrl = new URL(routes.login, request.url);
  loginUrl.searchParams.set(REDIRECT_QUERY_PARAM, pathname + search);
  return NextResponse.redirect(loginUrl);
}
