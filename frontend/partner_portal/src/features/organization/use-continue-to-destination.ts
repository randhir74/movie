"use client";

import { useRouter } from "next/navigation";
import { useTransition } from "react";

import { REDIRECT_QUERY_PARAM, routes } from "@filmxfund/shared/config/routes";
import { getRedirectPathFromLocation } from "@filmxfund/shared/lib/navigation";

/**
 * Leaves organization setup for where the partner was headed (the `next` param
 * set by the login flow), or the dashboard. Used by both Skip and Save.
 */
export function useContinueToDestination() {
  const router = useRouter();
  const [isNavigating, startNavigation] = useTransition();

  const continueToDestination = () => {
    const destination = getRedirectPathFromLocation(REDIRECT_QUERY_PARAM, routes.dashboard);
    startNavigation(() => router.replace(destination));
  };

  return { continueToDestination, isNavigating };
}
