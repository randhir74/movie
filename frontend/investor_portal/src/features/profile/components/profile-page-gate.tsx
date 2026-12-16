import { getProfile, requireCompletedSetup } from "../session";
import { ProfileView } from "./profile-view";

/** Loads the signed-in creator's profile. Request-time: render inside <Suspense>. */
export async function ProfilePageGate() {
  await requireCompletedSetup();
  const profile = await getProfile();
  return <ProfileView profile={profile} />;
}
