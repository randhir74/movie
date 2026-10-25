import type { NextRequest } from "next/server";

import { routes } from "@filmxfund/shared/config/routes";
import { redirectSignedOutVisitor } from "@filmxfund/shared/features/auth/route-guard";

import { partnerRoutes, PORTAL } from "@/config/portal";

const protectedPaths = [routes.dashboard, partnerRoutes.organizationSetup];

export function proxy(request: NextRequest) {
  return redirectSignedOutVisitor(request, PORTAL, protectedPaths);
}

// Must be static literals (Next.js reads this at build time). Keep in sync with protectedPaths.
export const config = {
  matcher: ["/dashboard/:path*", "/onboarding/:path*"],
};
