import type { ReactNode } from "react";

import type { Portal } from "@filmxfund/shared/config/routes";

import { requireSession } from "../session";

export interface SessionGateProps {
  portal: Portal;
  children: ReactNode;
}

/**
 * Renders children only for a signed-in user of this portal; otherwise
 * redirects to login. Request-time: wrap in <Suspense>.
 */
export async function SessionGate({ portal, children }: SessionGateProps) {
  await requireSession(portal);
  return children;
}
