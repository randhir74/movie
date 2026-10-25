import { z } from "zod";

import {
  DEFAULT_WEBSITE_SCHEME,
  ORGANIZATION_TYPES,
  REGISTRATION_NUMBER_PATTERNS,
} from "./constants";
import { organizationContent } from "./content";
import type { Organization, OrganizationType, UpdateOrganizationRequest } from "./types";

const { validation } = organizationContent;

/** Form field -> API field. */
export const organizationApiFields = {
  orgName: "org_name",
  displayName: "display_name",
  orgType: "org_type",
  cin: "cin",
  llpin: "llpin",
  gstin: "gstin",
  address: "address",
  website: "website",
} as const satisfies Record<string, keyof UpdateOrganizationRequest>;

export type OrganizationFormField = keyof typeof organizationApiFields;

/** Fields that can't be emptied once saved (the backend rejects a blank value; website can be cleared). */
const FIELDS_REQUIRED_ONCE_SAVED = [
  "orgName",
  "displayName",
  "address",
  "cin",
  "llpin",
  "gstin",
] as const satisfies readonly OrganizationFormField[];

const HAS_URL_SCHEME = /^[a-z][a-z\d+.-]*:\/\//i;

const registrationNumberSchema = (pattern: RegExp, message: string) =>
  z
    .string()
    .trim()
    .toUpperCase()
    .refine((value) => value === "" || pattern.test(value), message);

/** "lanternpictures.in" -> "https://lanternpictures.in"; "" stays "". */
const websiteSchema = z
  .string()
  .trim()
  .transform((value) =>
    value && !HAS_URL_SCHEME.test(value) ? `${DEFAULT_WEBSITE_SCHEME}${value}` : value,
  )
  .pipe(
    z.union([
      z.literal(""),
      z.url({ protocol: /^https?$/, hostname: z.regexes.domain, error: validation.websiteInvalid }),
    ]),
  );

const organizationTypeValues = ORGANIZATION_TYPES.map((type) => type.value) as [
  OrganizationType,
  ...OrganizationType[],
];

const organizationFormShape = z.object({
  orgName: z.string().trim(),
  displayName: z.string().trim(),
  orgType: z.union([z.literal(""), z.enum(organizationTypeValues)]),
  cin: registrationNumberSchema(REGISTRATION_NUMBER_PATTERNS.cin, validation.cinInvalid),
  llpin: registrationNumberSchema(REGISTRATION_NUMBER_PATTERNS.llpin, validation.llpinInvalid),
  gstin: registrationNumberSchema(REGISTRATION_NUMBER_PATTERNS.gstin, validation.gstinInvalid),
  address: z.string().trim(),
  website: websiteSchema,
});

export type OrganizationFormInput = z.input<typeof organizationFormShape>;
export type OrganizationFormOutput = z.output<typeof organizationFormShape>;

/** The registration number field this type shows (CIN or LLPIN), if any. */
export function getRegistrationNumberField(orgType: OrganizationType | "") {
  return ORGANIZATION_TYPES.find((type) => type.value === orgType)?.registrationNumber ?? null;
}

/** Whether a field is on screen and sent for this organization type. */
function isFieldInUse(field: OrganizationFormField, orgType: OrganizationType | ""): boolean {
  if (field === "cin" || field === "llpin") return getRegistrationNumberField(orgType) === field;
  return true;
}

/**
 * Every field is optional, but a value that was saved before can't be emptied
 * (except the website). `saved` is the organization as loaded.
 */
export function createOrganizationFormSchema(saved: Organization) {
  return organizationFormShape.superRefine((values, context) => {
    for (const field of FIELDS_REQUIRED_ONCE_SAVED) {
      const wasSaved = saved[organizationApiFields[field]] !== "";
      if (wasSaved && values[field] === "" && isFieldInUse(field, values.orgType)) {
        context.addIssue({ code: "custom", path: [field], message: validation.requiredOnceSaved });
      }
    }
  });
}

/** Organization from the API -> form defaults. */
export function toOrganizationFormValues(organization: Organization): OrganizationFormInput {
  return {
    orgName: organization.org_name,
    displayName: organization.display_name,
    orgType: organization.org_type,
    cin: organization.cin,
    llpin: organization.llpin,
    gstin: organization.gstin,
    address: organization.address,
    website: organization.website,
  };
}

/**
 * Validated form -> partial update with only what changed. Empty fields are left
 * out (they can't be sent blank), except a cleared website. The registration
 * number of a type that isn't selected is left out.
 */
export function toUpdateOrganizationRequest(
  values: OrganizationFormOutput,
  saved: Organization,
): UpdateOrganizationRequest {
  const request: Record<string, string> = {};
  for (const field of Object.keys(organizationApiFields) as OrganizationFormField[]) {
    const apiField = organizationApiFields[field];
    const value = values[field];
    const isClearedWebsite = field === "website" && value === "";
    if (!isFieldInUse(field, values.orgType) || value === saved[apiField]) continue;
    if (value !== "" || isClearedWebsite) request[apiField] = value;
  }
  return request as UpdateOrganizationRequest;
}
