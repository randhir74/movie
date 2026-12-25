import type { CompressTarget } from "./types";

const BYTES_PER_MB = 1024 * 1024;

/**
 * Hard upload ceiling. Mirrors the backend video limit `media.max_video_bytes`
 * in `config/<env>.yml` (default 500 MB) — keep the two in sync. A file over this
 * is rejected in the browser before any upload, because the server rejects it too.
 */
export const MAX_VIDEO_BYTES = 500 * BYTES_PER_MB;

/**
 * Below this, compression is skipped: re-encoding a tiny clip costs quality for
 * no meaningful size gain, and the server re-encodes it anyway.
 */
export const COMPRESS_FLOOR_BYTES = 5 * BYTES_PER_MB;

/** The encode target: a ≤720p bounding box, matching the server's re-encode. */
export const DEFAULT_TARGET: CompressTarget = {
  maxWidth: 1280,
  maxHeight: 720,
  videoBitrateBitsPerSecond: 2_000_000,
  mimeType: "video/mp4",
};
