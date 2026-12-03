import type { SocialPlatform } from "./types";

/**
 * Profile rules. Mirror backend/config/constants.go (PROF-009–018); the backend
 * enforces them, these give instant feedback in the form.
 */
export const NAME_MAX_LENGTH = 100;
export const USERNAME_MIN_LENGTH = 3;
export const USERNAME_MAX_LENGTH = 30;
/** Lower-case letters, digits, dots and underscores. */
export const USERNAME_PATTERN = /^[a-z0-9._]+$/;
export const USERNAME_PREFIX = "@";
export const BIO_MAX_LENGTH = 300;

export const MAX_CATEGORIES = 3;
export const MAX_SOCIAL_PROFILES = 6;
export const MAX_WORK_LINKS = 5;
export const LINK_TITLE_MAX_LENGTH = 100;

export const PHOTO_MAX_BYTES = 5 * 1024 * 1024;
export const PHOTO_ACCEPTED_TYPES = ["image/jpeg", "image/png", "image/webp"] as const;
/** Multipart form field the backend reads the photo from. */
export const PHOTO_FORM_FIELD = "photo";

/** Wait after the last keystroke before checking a username. */
export const USERNAME_CHECK_DELAY_MS = 400;

/** Social platforms in picker order, with their display names. */
export const SOCIAL_PLATFORMS: readonly { value: SocialPlatform; label: string }[] = [
  { value: "INSTAGRAM", label: "Instagram" },
  { value: "YOUTUBE", label: "YouTube" },
  { value: "FACEBOOK", label: "Facebook" },
  { value: "X", label: "X" },
  { value: "LINKEDIN", label: "LinkedIn" },
  { value: "OTHER", label: "Other" },
];

export const DEFAULT_SOCIAL_PLATFORM: SocialPlatform = "INSTAGRAM";

export function socialPlatformLabel(platform: SocialPlatform): string {
  return SOCIAL_PLATFORMS.find((option) => option.value === platform)?.label ?? platform;
}

/** Profile setup has three steps: about you, your craft, your work. */
export const SETUP_STEP_COUNT = 3;
