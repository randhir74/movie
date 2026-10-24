import { authContent } from "@filmxfund/shared/features/auth/content";
import { HTTP_STATUS } from "@filmxfund/shared/features/auth/errors";
import { ApiError } from "@filmxfund/shared/lib/api/client";

import { signupContent } from "./content";

export function getSignupErrorMessage(error: unknown): string {
  if (!(error instanceof ApiError)) return authContent.errors.generic;

  switch (error.status) {
    case HTTP_STATUS.unauthorized:
      return signupContent.errors.sessionExpired;
    case HTTP_STATUS.conflict:
      return signupContent.errors.profileExists;
    default:
      return authContent.errors.generic;
  }
}
