import { redirect } from "next/navigation";
import type { ReactNode } from "react";

import { routes, type Portal } from "@/config/routes";

import { hasCompletedProfile, requireSession } from "../session";

export interface SessionGateProps {
  portal: Portal;
  children: ReactNode;
}

/**
 * Renders children only for a signed-in user with a completed profile;
 * otherwise redirects to login or to finish signup. Wrap in <Suspense>.
 */
export async function SessionGate({ portal, children }: SessionGateProps) {
  const me = await requireSession(portal);
  if (!hasCompletedProfile(me)) redirect(routes.signup);
  return children;
}
