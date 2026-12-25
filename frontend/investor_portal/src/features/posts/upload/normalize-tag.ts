import { MAX_TAG_LENGTH } from "../constants";

/**
 * Normalizes one raw topic into its canonical form, or "" to drop it. Mirrors
 * the backend `tags.normalizeOne` exactly (ASCII only): strip a leading `#`,
 * lowercase, reduce every run of non-[a-z0-9] characters (spaces, punctuation,
 * user-typed hyphens) to a single `-`, trim the ends, and drop anything empty or
 * longer than MAX_TAG_LENGTH. Server normalization is authoritative; this is UX.
 */
export function normalizeTag(raw: string): string {
  const name = raw
    .trim()
    .replace(/^#/, "")
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
  if (name === "" || name.length > MAX_TAG_LENGTH) return "";
  return name;
}
