import { authContent } from "@filmxfund/shared/features/auth/content";
import { HTTP_STATUS } from "@filmxfund/shared/features/auth/errors";
import { ApiError } from "@filmxfund/shared/lib/api/client";

import { organizationContent } from "./content";
import { organizationApiFields, type OrganizationFormField } from "./schemas";
import { organizationErrorFields } from "./types";

const { errors } = organizationContent;

/** A message for one form field (shown on the input) or for the whole form. */
export type OrganizationSaveError =
  { field: OrganizationFormField; message: string } | { field: null; message: string };

/** Short names used inside the duplicate message: "This CIN is already registered…". */
const duplicateFieldLabels: Partial<Record<OrganizationFormField, string>> = {
  cin: "CIN",
  llpin: "LLPIN",
  gstin: "GSTIN",
};

function toFormField(apiField: string | undefined): OrganizationFormField | undefined {
  return (Object.keys(organizationApiFields) as OrganizationFormField[]).find(
    (field) => organizationApiFields[field] === apiField,
  );
}

export function getOrganizationSaveError(error: unknown): OrganizationSaveError {
  if (!(error instanceof ApiError)) return { field: null, message: authContent.errors.generic };

  switch (error.status) {
    case HTTP_STATUS.conflict: {
      const field = toFormField(error.stringField(organizationErrorFields.duplicateField));
      const label = field && duplicateFieldLabels[field];
      return field && label
        ? { field, message: errors.duplicate(label) }
        : { field: null, message: authContent.errors.generic };
    }
    case HTTP_STATUS.unprocessableEntity:
      return { field: null, message: errors.invalid };
    case HTTP_STATUS.unauthorized:
      return { field: null, message: errors.sessionExpired };
    default:
      return { field: null, message: authContent.errors.generic };
  }
}
