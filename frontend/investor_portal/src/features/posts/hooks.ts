"use client";

import { useCallback, useEffect, useRef, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";

import { postsApi } from "./api";
import { prepareVideoForUpload } from "./compression";
import { MAX_POST_ITEMS } from "./constants";
import { uploadErrorMessage } from "./errors";
import type { Post } from "./types";
import { resumableUploader } from "./upload";
import type { UploadHandle } from "./upload";
import { checkMediaFile, type MediaKind } from "./upload/validate";

export const postKeys = {
  detail: (id: string) => ["post", id] as const,
};

/** How often the watch page re-checks a still-processing post. */
const PROCESSING_POLL_MS = 2500;

/** Uploads a new post in one multipart request (fallback for small videos). */
export function useCreatePost() {
  return useMutation({ mutationFn: postsApi.create });
}

/** One picked item in the composer: its file, live upload progress, and result. */
export interface UploadItem {
  id: string;
  file: File;
  kind: MediaKind;
  previewUrl: string;
  altText: string;
  progress: number; // 0..1
  status: "uploading" | "done" | "error";
  uploadId: string | null;
  error: string | null;
}

/** Why a picked file was not added to the composer. */
export interface AddRejection {
  name: string;
  reason: "unsupported_type" | "too_large" | "too_many";
}

/**
 * Manages the gallery composer: adds photos/videos, uploads each resumably with
 * its own progress, supports reorder / remove / alt text / retry, and reports
 * when the whole set is ready to finalize. Aborts in-flight uploads and revokes
 * previews on unmount, so leaving the page leaks nothing.
 */
export function useMediaUpload() {
  const [items, setItems] = useState<UploadItem[]>([]);
  const handles = useRef<Map<string, UploadHandle>>(new Map());
  const itemsRef = useRef<UploadItem[]>([]);

  // Keep the latest items in a ref so event callbacks and the unmount cleanup
  // read current values without re-subscribing.
  useEffect(() => {
    itemsRef.current = items;
  }, [items]);

  useEffect(() => {
    const activeHandles = handles.current;
    return () => {
      activeHandles.forEach((handle) => handle.abort());
      itemsRef.current.forEach((item) => URL.revokeObjectURL(item.previewUrl));
    };
  }, []);

  const patch = useCallback((id: string, changes: Partial<UploadItem>) => {
    setItems((previous) =>
      previous.map((item) => (item.id === id ? { ...item, ...changes } : item)),
    );
  }, []);

  const startUpload = useCallback(
    (item: UploadItem) => {
      const begin = (file: File) => {
        const handle = resumableUploader.start({
          file,
          onProgress: ({ bytesUploaded, bytesTotal }) =>
            patch(item.id, { progress: bytesTotal > 0 ? bytesUploaded / bytesTotal : 0 }),
          onSuccess: (uploadId) => patch(item.id, { status: "done", uploadId, progress: 1 }),
          onError: (uploadError) =>
            patch(item.id, { status: "error", error: uploadErrorMessage(uploadError) }),
        });
        handles.current.set(item.id, handle);
      };
      // Videos go through the (passthrough today) compression step first; it never
      // rejects, so the catch is defensive. Photos upload as-is.
      if (item.kind === "video") {
        prepareVideoForUpload(item.file)
          .then((prepared) => begin(prepared.file))
          .catch(() => begin(item.file));
      } else {
        begin(item.file);
      }
    },
    [patch],
  );

  const addFiles = useCallback(
    (fileList: FileList | File[]): AddRejection[] => {
      const rejected: AddRejection[] = [];
      const added: UploadItem[] = [];
      let count = itemsRef.current.length;
      for (const file of Array.from(fileList)) {
        if (count >= MAX_POST_ITEMS) {
          rejected.push({ name: file.name, reason: "too_many" });
          continue;
        }
        const check = checkMediaFile(file);
        if ("error" in check) {
          rejected.push({ name: file.name, reason: check.error });
          continue;
        }
        added.push({
          id: crypto.randomUUID(),
          file,
          kind: check.kind,
          previewUrl: URL.createObjectURL(file),
          altText: "",
          progress: 0,
          status: "uploading",
          uploadId: null,
          error: null,
        });
        count += 1;
      }
      if (added.length > 0) {
        setItems((previous) => [...previous, ...added]);
        added.forEach(startUpload);
      }
      return rejected;
    },
    [startUpload],
  );

  const removeItem = useCallback((id: string) => {
    handles.current.get(id)?.abort();
    handles.current.delete(id);
    setItems((previous) => {
      const target = previous.find((item) => item.id === id);
      if (target) URL.revokeObjectURL(target.previewUrl);
      return previous.filter((item) => item.id !== id);
    });
  }, []);

  const moveItem = useCallback((id: string, direction: -1 | 1) => {
    setItems((previous) => {
      const index = previous.findIndex((item) => item.id === id);
      const target = index + direction;
      if (index < 0 || target < 0 || target >= previous.length) return previous;
      const next = [...previous];
      [next[index], next[target]] = [next[target], next[index]];
      return next;
    });
  }, []);

  // Drag-reorder: pull one item out and splice it in at a new index (clamped).
  const reorderItem = useCallback((id: string, toIndex: number) => {
    setItems((previous) => {
      const from = previous.findIndex((item) => item.id === id);
      if (from < 0) return previous;
      const target = Math.max(0, Math.min(toIndex, previous.length - 1));
      if (from === target) return previous;
      const next = [...previous];
      const [moved] = next.splice(from, 1);
      next.splice(target, 0, moved);
      return next;
    });
  }, []);

  const setAltText = useCallback((id: string, altText: string) => patch(id, { altText }), [patch]);

  const retryItem = useCallback(
    (id: string) => {
      const item = itemsRef.current.find((candidate) => candidate.id === id);
      if (!item) return;
      patch(id, { status: "uploading", error: null, progress: 0 });
      startUpload(item);
    },
    [patch, startUpload],
  );

  const reset = useCallback(() => {
    handles.current.forEach((handle) => handle.abort());
    handles.current.clear();
    itemsRef.current.forEach((item) => URL.revokeObjectURL(item.previewUrl));
    setItems([]);
  }, []);

  const isUploading = items.some((item) => item.status === "uploading");
  const hasError = items.some((item) => item.status === "error");
  const canFinalize = items.length > 0 && items.every((item) => item.status === "done");
  const overallProgress =
    items.length === 0 ? 0 : items.reduce((sum, item) => sum + item.progress, 0) / items.length;

  return {
    items,
    addFiles,
    removeItem,
    moveItem,
    reorderItem,
    setAltText,
    retryItem,
    reset,
    isUploading,
    hasError,
    canFinalize,
    overallProgress,
  };
}

/** Finalizes the composed, fully-uploaded gallery into one post. */
export function useFinalizePost() {
  return useMutation({ mutationFn: postsApi.createFromUploads });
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
