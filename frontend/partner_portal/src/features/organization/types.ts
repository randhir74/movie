/** Mirrors backend/internal/user/dto/organization_dto.go — keep in sync. */

/** models.OrganizationTypes in the backend. */
export type OrganizationType =
  "PRIVATE_LIMITED" | "PUBLIC_LIMITED" | "LLP" | "PARTNERSHIP" | "INDIVIDUAL" | "OTHERS";

/** Details not provided yet are "". */
export interface Organization {
  id: string;
  partner_user_id: string;
  org_name: string;
  org_type: OrganizationType | "";
  display_name: string;
  /** Copied from the partner's verified login email at signup; not editable. */
  email: string;
  cin: string;
  llpin: string;
  gstin: string;
  address: string;
  website: string;
  created_at: string;
  updated_at: string;
}

/**
 * Partial update: only the fields sent are changed. Sent fields can't be blank,
 * except `website`, which "" clears.
 */
export interface UpdateOrganizationRequest {
  org_name?: string;
  org_type?: OrganizationType;
  display_name?: string;
  cin?: string;
  llpin?: string;
  gstin?: string;
  address?: string;
  website?: string;
}

/** Extra field the backend adds to a 409: which unique value is taken. */
export const organizationErrorFields = {
  duplicateField: "field",
} as const;
