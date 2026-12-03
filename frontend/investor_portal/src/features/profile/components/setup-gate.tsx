import { redirect } from "next/navigation";

import { routes } from "@filmxfund/shared/config/routes";
import { requireSession } from "@filmxfund/shared/features/auth/session";

import { getCategories, getProfile, hasCompletedSetup } from "../session";
import { ProfileSetup } from "./profile-setup";

/**
 * Profile setup is for a signed-in user who hasn't applied as a creator yet.
 * Request-time: render inside <Suspense>.
 */
export async function SetupGate() {
  const me = await requireSession();
  if (hasCompletedSetup(me)) redirect(routes.profile);
  const [profile, categories] = await Promise.all([getProfile(), getCategories()]);
  return <ProfileSetup profile={profile} categories={categories} />;
}
