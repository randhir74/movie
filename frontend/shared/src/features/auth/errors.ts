import { ApiError } from "@/lib/api/client";

import { authContent } from "./content";
import { otpErrorFields } from "./types";

const { errors } = authContent;

const HTTP_STATUS = {
  unauthorized: 401,
  forbidden: 403,
  conflict: 409,
  unprocessableEntity: 422,
  tooManyRequests: 429,
} as const;

/** Seconds to wait before another code can be sent, if the error says so. */
export function getResendWaitSeconds(error: unknown): number | undefined {
  if (!(error instanceof ApiError) || error.status !== HTTP_STATUS.tooManyRequests)
    return undefined;
  return error.numberField(otpErrorFields.resendIn);
}

/** True when the error is about the phone number itself (show it on the field). */
export function isInvalidPhoneError(error: unknown): boolean {
  return error instanceof ApiError && error.status === HTTP_STATUS.unprocessableEntity;
}

export function getSendOtpErrorMessage(error: unknown): string {
  const waitSeconds = getResendWaitSeconds(error);
  if (waitSeconds !== undefined) return errors.resendWait(waitSeconds);
  return errors.generic;
}

export function getVerifyOtpErrorMessage(error: unknown): string {
  if (!(error instanceof ApiError)) return errors.generic;

  switch (error.status) {
    case HTTP_STATUS.unauthorized: {
      const attemptsRemaining = error.numberField(otpErrorFields.attemptsRemaining);
      return attemptsRemaining === undefined
        ? errors.otpExpired
        : errors.otpIncorrect(attemptsRemaining);
    }
    case HTTP_STATUS.forbidden:
      return errors.accountInactive;
    default:
      return errors.generic;
  }
}

export function getSignupErrorMessage(error: unknown): string {
  if (!(error instanceof ApiError)) return errors.generic;

  switch (error.status) {
    case HTTP_STATUS.unauthorized:
      return errors.sessionExpired;
    case HTTP_STATUS.conflict:
      return errors.profileExists;
    default:
      return errors.generic;
  }
}
