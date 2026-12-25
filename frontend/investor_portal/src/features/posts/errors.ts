import { postsContent } from "./content";

/**
 * Turns an upload or finalize failure into a user-facing message. File size and
 * type are validated before upload, so here we only need a safe generic message;
 * the composer shows per-item state for anything more specific.
 */
export function uploadErrorMessage(error: unknown): string {
  void error; // size/type are validated before upload; everything else is generic
  return postsContent.upload.failed;
}
