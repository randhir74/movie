import "server-only";

import { serverFetch } from "@filmxfund/shared/lib/api/server";

import type { Category, Post } from "./types";

/** Server-side reads for the post pages. Request-time: call inside <Suspense>. */
export function getPost(id: string): Promise<Post> {
  return serverFetch<Post>(`/posts/${id}`);
}

export function getCategories(): Promise<Category[]> {
  return serverFetch<Category[]>("/categories");
}
