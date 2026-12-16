"use client";

import { useMutation, useQuery } from "@tanstack/react-query";

import { postsApi } from "./api";
import type { Post } from "./types";

export const postKeys = {
  detail: (id: string) => ["post", id] as const,
};

/** How often the watch page re-checks a still-processing post. */
const PROCESSING_POLL_MS = 2500;

/** Uploads a new post (multipart). */
export function useCreatePost() {
  return useMutation({ mutationFn: postsApi.create });
}

/**
 * One post, starting from what the server rendered. While it is still
 * processing, it re-fetches every few seconds until the status settles, so the
 * player appears on its own once the video is ready.
 */
export function usePost(id: string, initialPost: Post) {
  return useQuery({
    queryKey: postKeys.detail(id),
    queryFn: () => postsApi.get(id),
    initialData: initialPost,
    refetchInterval: (query) => {
      const status = query.state.data?.processing_status;
      return status === "READY" || status === "FAILED" ? false : PROCESSING_POLL_MS;
    },
  });
}
