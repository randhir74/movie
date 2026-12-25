import { MAX_VIDEO_BYTES } from "./constants";

/** The one hard rejection reason; `null` means the file is allowed. */
export type VideoValidationError = "too_large";

/**
 * Checks a chosen video against the hard upload limit (mirrors the backend).
 * Returns a reason code — not user copy — so it stays decoupled from `content.ts`
 * and easy to unit-test. Runs before compression, so no later step deals with an
 * impossibly-large file.
 */
export function validateVideoFile(
  file: File,
  maxBytes: number = MAX_VIDEO_BYTES,
): VideoValidationError | null {
  if (file.size > maxBytes) return "too_large";
  return null;
}
