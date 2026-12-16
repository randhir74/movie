import { requireSession } from "@filmxfund/shared/features/auth/session";

import { getCategories } from "../session";
import { UploadPost } from "./upload-post";

/** Signed-in users upload a post. Request-time: render inside <Suspense>. */
export async function UploadGate() {
  await requireSession();
  const categories = await getCategories();
  return <UploadPost categories={categories} />;
}
