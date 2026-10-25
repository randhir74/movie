import type { Me } from "@filmxfund/shared/features/auth/types";

/** A new number has a session but no name until signup is completed. */
export function hasCompletedProfile(me: Me): boolean {
  return me.first_name.trim() !== "";
}
