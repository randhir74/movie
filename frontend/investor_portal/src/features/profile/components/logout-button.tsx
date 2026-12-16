"use client";

import { LoaderCircle, LogOut } from "lucide-react";
import { useRouter } from "next/navigation";
import { useTransition } from "react";

import { routes } from "@filmxfund/shared/config/routes";
import { useLogout } from "@filmxfund/shared/features/auth/hooks";
import { cn } from "@filmxfund/shared/lib/utils";

import { profileContent } from "../content";

const content = profileContent.profile;

export interface LogoutButtonProps {
  className?: string;
}

/** Ends the session and returns to login. */
export function LogoutButton({ className }: LogoutButtonProps) {
  const router = useRouter();
  const logout = useLogout();
  const [isNavigating, startNavigation] = useTransition();
  const isPending = logout.isPending || isNavigating;
  const Icon = isPending ? LoaderCircle : LogOut;

  const handleLogout = () =>
    logout.mutate(undefined, {
      onSettled: () => startNavigation(() => router.replace(routes.login)),
    });

  return (
    <button type="button" onClick={handleLogout} disabled={isPending} className={className}>
      <Icon aria-hidden className={cn("size-4", isPending && "animate-spin")} />
      {isPending ? content.loggingOut : content.logout}
    </button>
  );
}
