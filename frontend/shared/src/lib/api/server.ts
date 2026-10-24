import "server-only";

import { cookies } from "next/headers";

import { serverEnv } from "@filmxfund/shared/lib/env";

import { buildInit, parseResponse, type RequestOptions } from "./client";

/**
 * Server Component / Server Action client. Talks to the Go backend directly
 * and forwards the incoming request's cookies so the user's session applies.
 *
 * Reading cookies makes the caller request-time: with Cache Components on, render
 * anything that awaits this inside a <Suspense> boundary.
 */
export async function serverFetch<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const cookieHeader = (await cookies()).toString();
  const init = buildInit(options);

  const response = await fetch(`${serverEnv.BACKEND_URL}/api${path}`, {
    ...init,
    headers: { ...init.headers, ...(cookieHeader && { Cookie: cookieHeader }) },
    cache: "no-store",
  });
  return parseResponse<T>(response);
}
