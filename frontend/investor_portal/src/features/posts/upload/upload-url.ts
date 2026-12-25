/** Extracts the upload id (the last path segment) from a tus upload URL, e.g.
 * "/api/uploads/9b1f…" -> "9b1f…". Returns "" for a null/empty url. */
export function uploadIdFromUrl(url: string | null): string {
  if (!url) return "";
  const withoutTrailingSlash = url.replace(/\/+$/, "");
  return withoutTrailingSlash.slice(withoutTrailingSlash.lastIndexOf("/") + 1);
}
