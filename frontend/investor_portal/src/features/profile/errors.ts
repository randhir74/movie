import { HTTP_STATUS } from "@filmxfund/shared/features/auth/errors";
import { ApiError } from "@filmxfund/shared/lib/api/client";

import { profileContent } from "./content";

const { errors } = profileContent;

/** Statuses the photo upload uses on top of the shared ones. */
const PHOTO_STATUS = {
  payloadTooLarge: 413,
  unsupportedMediaType: 415,
} as const;

const defaultMessages: Record<number, string> = {
  [HTTP_STATUS.unauthorized]: errors.sessionExpired,
  [HTTP_STATUS.unprocessableEntity]: errors.invalid,
  [PHOTO_STATUS.payloadTooLarge]: errors.photoTooLarge,
  [PHOTO_STATUS.unsupportedMediaType]: errors.photoType,
};

/**
 * A message for an error from the profile and creator endpoints, chosen by
 * status. `messagesByStatus` gives the meaning a status has for one endpoint,
 * e.g. 409 on the username form means the username is taken.
 */
export function getProfileErrorMessage(
  error: unknown,
  messagesByStatus: Partial<Record<number, string>> = {},
): string {
  if (!(error instanceof ApiError)) return errors.generic;
  return messagesByStatus[error.status] ?? defaultMessages[error.status] ?? errors.generic;
}

/** True if the error is an API error with this status. */
export function hasStatus(error: unknown, status: number): boolean {
  return error instanceof ApiError && error.status === status;
}
