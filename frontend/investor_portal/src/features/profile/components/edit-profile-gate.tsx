import { getCategories, getProfile, requireCompletedSetup } from "../session";
import { EditProfile } from "./edit-profile";

/** Loads what edit profile needs. Request-time: render inside <Suspense>. */
export async function EditProfileGate() {
  await requireCompletedSetup();
  const [profile, categories] = await Promise.all([getProfile(), getCategories()]);
  return <EditProfile initialProfile={profile} categories={categories} />;
}
