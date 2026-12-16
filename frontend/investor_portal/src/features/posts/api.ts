import { apiFetch, apiUpload } from "@filmxfund/shared/lib/api/client";

import type { Post } from "./types";

export const VIDEO_FORM_FIELD = "video";

export interface CreatePostInput {
  video: File;
  caption: string;
  crafts: string[];
}

/** Browser calls for posts (backend cmd/api/main.go: /api/posts). */
export const postsApi = {
  get: (id: string) => apiFetch<Post>(`/posts/${id}`),

  create: ({ video, caption, crafts }: CreatePostInput) => {
    const formData = new FormData();
    formData.append(VIDEO_FORM_FIELD, video);
    if (caption) formData.append("caption", caption);
    for (const craft of crafts) formData.append("crafts", craft);
    return apiUpload<Post>("/posts", formData);
  },
};
