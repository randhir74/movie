import { MAX_PHOTO_BYTES, MAX_VIDEO_BYTES } from "../constants";

export type MediaKind = "photo" | "video";

export type MediaFileCheck = { kind: MediaKind } | { error: "unsupported_type" | "too_large" };

/** The kind of a picked file from its MIME type, or null if it's neither. */
export function mediaKind(file: File): MediaKind | null {
  if (file.type.startsWith("image/")) return "photo";
  if (file.type.startsWith("video/")) return "video";
  return null;
}

/**
 * Checks one picked file against the per-kind size limit. Pure — so the uploader
 * can reject before any network work and show which file was wrong.
 */
export function checkMediaFile(file: File): MediaFileCheck {
  const kind = mediaKind(file);
  if (kind === null) return { error: "unsupported_type" };
  const limit = kind === "photo" ? MAX_PHOTO_BYTES : MAX_VIDEO_BYTES;
  if (file.size > limit) return { error: "too_large" };
  return { kind };
}
