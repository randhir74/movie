import "server-only";

import { serverFetch } from "@filmxfund/shared/lib/api/server";

import type { Organization } from "./types";

/** The signed-in partner's organization. Request-time: call inside <Suspense>. */
export function getOrganization(): Promise<Organization> {
  return serverFetch<Organization>("/partner/organization");
}
