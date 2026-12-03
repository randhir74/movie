import type { NextRequest } from "next/server";

import { routes } from "@filmxfund/shared/config/routes";
import { redirectSignedOutVisitor } from "@filmxfund/shared/features/auth/route-guard";

/** Pages that need a session: profile setup and the profile pages. */
const protectedPaths = [routes.setup, routes.profile];

export function proxy(request: NextRequest) {
  return redirectSignedOutVisitor(request, protectedPaths);
}

// Must be static literals (Next.js reads this at build time). Keep in sync with protectedPaths.
export const config = {
  matcher: ["/setup", "/profile/:path*"],
};
