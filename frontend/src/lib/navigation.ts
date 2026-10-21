/**
 * Returns `candidate` if it is a same-site path, otherwise `fallback`.
 * Blocks open redirects such as "https://evil.com" or "//evil.com".
 */
export function getSafeRedirectPath(
  candidate: string | null | undefined,
  fallback: string,
): string {
  if (!candidate || !candidate.startsWith("/") || candidate.startsWith("//")) return fallback;
  if (candidate.includes("\\")) return fallback;
  return candidate;
}

/**
 * Reads a redirect target from the current URL's query string. Call from event
 * handlers only (it reads `window`), which keeps pages statically renderable.
 */
export function getRedirectPathFromLocation(queryParam: string, fallback: string): string {
  const candidate = new URLSearchParams(window.location.search).get(queryParam);
  return getSafeRedirectPath(candidate, fallback);
}

/** Appends a "return to" query param: ("/signup", "next", "/films") -> "/signup?next=%2Ffilms". */
export function withRedirectParam(path: string, queryParam: string, redirectPath: string): string {
  return `${path}?${new URLSearchParams({ [queryParam]: redirectPath })}`;
}
