import type { Organization } from "./types";

/** True once the partner has given at least the legal name and type. */
export function hasOrganizationDetails(organization: Organization): boolean {
  return organization.org_name !== "" && organization.org_type !== "";
}
