import { notFound } from "next/navigation";

import { requireSession } from "@filmxfund/shared/features/auth/session";
import { ApiError } from "@filmxfund/shared/lib/api/client";

import { getPost } from "../session";
import type { Post } from "../types";
import { WatchPost } from "./watch-post";

/** Loads one post, turning a 404 into Next's not-found page. */
async function loadPost(id: string): Promise<Post> {
  try {
    return await getPost(id);
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) notFound();
    throw error;
  }
}

/** Loads one post for a signed-in user. Request-time: render inside <Suspense>. */
export async function WatchGate({ id }: { id: string }) {
  await requireSession();
  const post = await loadPost(id);
  return <WatchPost initialPost={post} />;
}
