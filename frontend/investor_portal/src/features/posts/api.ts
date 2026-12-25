import { apiFetch, apiUpload } from "@filmxfund/shared/lib/api/client";

import type { Post } from "./types";

export const VIDEO_FORM_FIELD = "video";

export interface CreatePostInput {
  video: File;
  caption: string;
  crafts: string[];
}

export interface FinalizeItemInput {
  uploadId: string;
  altText?: string;
}

export interface CreatePostFromUploadsInput {
  items: FinalizeItemInput[];
  caption: string;
  crafts: string[];
  tags: string[];
  idempotencyKey: string;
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

  // Finalize completed resumable uploads into one ordered gallery post. Idempotent
  // on the server: the same idempotency_key returns the same post.
  createFromUploads: ({
    items,
    caption,
    crafts,
    tags,
    idempotencyKey,
  }: CreatePostFromUploadsInput) =>
    apiFetch<Post>("/posts/from-uploads", {
      method: "POST",
      body: {
        items: items.map((item) => ({ upload_id: item.uploadId, alt_text: item.altText ?? "" })),
        caption,
        crafts,
        tags,
        idempotency_key: idempotencyKey,
      },
    }),
};
