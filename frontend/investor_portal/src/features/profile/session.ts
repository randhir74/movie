import "server-only";

import { redirect } from "next/navigation";

import { routes } from "@filmxfund/shared/config/routes";
import { requireSession } from "@filmxfund/shared/features/auth/session";
import type { Me } from "@filmxfund/shared/features/auth/types";
import { serverFetch } from "@filmxfund/shared/lib/api/server";

import type { Category, Profile } from "./types";

/**
 * Server-side reads for the profile pages. Request-time: call inside a
 * <Suspense> boundary.
 */
export function getProfile(): Promise<Profile> {
  return serverFetch<Profile>("/users/me/profile");
}

export function getCategories(): Promise<Category[]> {
  return serverFetch<Category[]>("/categories");
}

/** True once the user has finished profile setup (applied as a creator). */
export function hasCompletedSetup(me: Me): boolean {
  return me.username !== "" && me.creator_status !== "";
}

/**
 * The signed-in user who has finished profile setup; redirects to login or to
 * setup otherwise.
 */
export async function requireCompletedSetup(): Promise<Me> {
  const me = await requireSession();
  if (!hasCompletedSetup(me)) redirect(routes.setup);
  return me;
}
