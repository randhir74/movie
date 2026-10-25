import type { NextRequest } from "next/server";

import { routes } from "@filmxfund/shared/config/routes";
import { redirectSignedOutVisitor } from "@filmxfund/shared/features/auth/route-guard";

import { investorRoutes, PORTAL } from "@/config/portal";

/** Signup completes a profile for a number that has just verified its OTP. */
const protectedPaths = [routes.dashboard, investorRoutes.signup];

export function proxy(request: NextRequest) {
  return redirectSignedOutVisitor(request, PORTAL, protectedPaths);
}

// Must be static literals (Next.js reads this at build time). Keep in sync with protectedPaths.
export const config = {
  matcher: ["/dashboard/:path*", "/signup"],
};
