import { redirect } from "next/navigation";
import type { ReactNode } from "react";

import { requireSession } from "@filmxfund/shared/features/auth/session";

import { investorRoutes, PORTAL } from "@/config/portal";

import { hasCompletedProfile } from "../profile";

export interface InvestorSessionGateProps {
  children: ReactNode;
}

/**
 * Renders children only for a signed-in investor who has finished signup;
 * otherwise redirects to login or to /signup. Wrap in <Suspense>.
 */
export async function InvestorSessionGate({ children }: InvestorSessionGateProps) {
  const me = await requireSession(PORTAL);
  if (!hasCompletedProfile(me)) redirect(investorRoutes.signup);
  return children;
}
