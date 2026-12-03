import "server-only";

import { redirect } from "next/navigation";

import { routes } from "@filmxfund/shared/config/routes";
import { ApiError } from "@filmxfund/shared/lib/api/client";
import { serverFetch } from "@filmxfund/shared/lib/api/server";

import type { Me } from "./types";

const SIGNED_OUT_STATUSES = new Set([401, 403]);

/**
 * Data Access Layer for the session in Server Components. The backend is the
 * source of truth; proxy.ts only does an optimistic cookie-presence check.
 * Request-time: call these inside a <Suspense> boundary.
 */
export async function getSession(): Promise<Me | null> {
  try {
    return await serverFetch<Me>("/me");
  } catch (error) {
    if (error instanceof ApiError && SIGNED_OUT_STATUSES.has(error.status)) return null;
    throw error;
  }
}

/** Returns the signed-in user, or redirects to login. */
export async function requireSession(): Promise<Me> {
  const me = await getSession();
  if (!me) redirect(routes.login);
  return me;
}
