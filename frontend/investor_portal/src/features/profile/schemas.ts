import { z } from "zod";

import {
  BIO_MAX_LENGTH,
  LINK_TITLE_MAX_LENGTH,
  MAX_CATEGORIES,
  MAX_SOCIAL_PROFILES,
  MAX_WORK_LINKS,
  NAME_MAX_LENGTH,
  USERNAME_MAX_LENGTH,
  USERNAME_MIN_LENGTH,
  USERNAME_PATTERN,
  USERNAME_PREFIX,
} from "./constants";
import { profileContent } from "./content";
import type { SocialPlatform } from "./types";

const { validation } = profileContent;

/** "@Asha.K " -> "asha.k", the way the backend stores usernames. */
export function normalizeUsername(input: string): string {
  const trimmed = input.trim();
  const withoutPrefix = trimmed.startsWith(USERNAME_PREFIX)
    ? trimmed.slice(USERNAME_PREFIX.length)
    : trimmed;
  return withoutPrefix.toLowerCase();
}

export const usernameSchema = z
  .string()
  .transform(normalizeUsername)
  .pipe(
    z
      .string()
      .min(USERNAME_MIN_LENGTH, validation.usernameLength)
      .max(USERNAME_MAX_LENGTH, validation.usernameLength)
      .regex(USERNAME_PATTERN, validation.usernameCharacters),
  );

export const aboutYouSchema = z.object({
  firstName: z
    .string()
    .trim()
    .min(1, validation.firstNameRequired)
    .max(NAME_MAX_LENGTH, validation.nameTooLong),
  lastName: z.string().trim().max(NAME_MAX_LENGTH, validation.nameTooLong),
  username: usernameSchema,
  bio: z.string().trim().max(BIO_MAX_LENGTH, validation.bioTooLong),
});
export type AboutYouInput = z.input<typeof aboutYouSchema>;
export type AboutYouOutput = z.output<typeof aboutYouSchema>;

export const categoriesSchema = z
  .array(z.string())
  .min(1, validation.categoriesRequired)
  .max(MAX_CATEGORIES);

/**
 * A link as typed: "https://" is optional; plain http is refused, as in the
 * backend (PROF-017).
 */
export const linkSchema = z
  .string()
  .trim()
  .transform((link) => (link.includes("://") ? link : `https://${link}`))
  .pipe(z.url({ protocol: /^https$/, hostname: z.regexes.domain, error: validation.linkInvalid }));

export const socialProfileSchema = z.object({
  platform: z.custom<SocialPlatform>(),
  url: linkSchema,
});

export const workLinkSchema = z.object({
  url: linkSchema,
  title: z.string().trim().max(LINK_TITLE_MAX_LENGTH, validation.titleTooLong),
});

export const workStepSchema = z
  .object({
    socialProfiles: z.array(socialProfileSchema).max(MAX_SOCIAL_PROFILES),
    workLinks: z.array(workLinkSchema).max(MAX_WORK_LINKS),
  })
  .refine((links) => links.socialProfiles.length + links.workLinks.length > 0, {
    message: validation.linksRequired,
    path: ["root"],
  });
export type WorkStepInput = z.input<typeof workStepSchema>;
export type WorkStepOutput = z.output<typeof workStepSchema>;

export type SocialProfileInput = z.input<typeof socialProfileSchema>;
export type SocialProfileOutput = z.output<typeof socialProfileSchema>;
export type WorkLinkInput = z.input<typeof workLinkSchema>;
export type WorkLinkOutput = z.output<typeof workLinkSchema>;
