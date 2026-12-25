/** The tus endpoint on our server (same-origin; next.config rewrites /api to the backend). */
export const UPLOAD_ENDPOINT = "/api/uploads";

/** Bytes per PATCH. Smaller chunks checkpoint progress more often and resume
 * with less re-send after a drop; larger chunks have less per-request overhead. */
export const UPLOAD_CHUNK_SIZE_BYTES = 8 * 1024 * 1024; // 8 MB

/** Back-off between automatic retries; an empty-ish first delay retries at once.
 * This is what makes a dropped connection resume on its own. */
export const UPLOAD_RETRY_DELAYS_MS = [0, 1000, 3000, 5000, 10000];
