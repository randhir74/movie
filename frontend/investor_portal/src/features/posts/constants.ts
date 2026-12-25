import { MAX_VIDEO_BYTES } from "./compression/constants";

/** Most photos + videos allowed in one gallery post (mirrors the backend MaxPostMediaItems). */
export const MAX_POST_ITEMS = 10;

/** Per-photo size limit (mirrors the backend MaxPhotoBytes). */
export const MAX_PHOTO_BYTES = 5 * 1024 * 1024;

/** Longest alt-text description per item (mirrors the backend MaxAltTextLength). */
export const MAX_ALT_TEXT_LENGTH = 300;

/** Most open topics (free-text tags) on one post (mirrors the backend MaxPostTags). */
export const MAX_POST_TAGS = 10;

/** Longest normalized topic (mirrors the backend MaxTagLength). */
export const MAX_TAG_LENGTH = 30;

export { MAX_VIDEO_BYTES };
