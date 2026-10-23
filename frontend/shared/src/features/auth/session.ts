import "server-only";

import { redirect } from "next/navigation";

import { routes, type Portal } from "@/config/routes";
import { ApiError } from "@/lib/api/client";
import { serverFetch } from "@/lib/api/server";

import type { Me } from "./types";

const SIGNED_OUT_STATUSES = new Set([401, 403]);

/**
 * Data Access Layer for the session in Server Components. The backend is the
 * source of truth; proxy.ts only does an optimistic cookie-presence check.
 * Request-time: call these inside a <Suspense> boundary.
 */
export async function getSession(portal: Portal): Promise<Me | null> {
  try {
    return await serverFetch<Me>(`/${portal}/me`);
  } catch (error) {
    if (error instanceof ApiError && SIGNED_OUT_STATUSES.has(error.status)) return null;
    throw error;
  }
}

/** Returns the signed-in user, or redirects to login. */
export async function requireSession(portal: Portal): Promise<Me> {
  const me = await getSession(portal);
  if (!me) redirect(routes.login);
  return me;
}

/** A new number has a session but no name until signup is completed. */
export function hasCompletedProfile(me: Me): boolean {
  return me.first_name.trim() !== "";
}
