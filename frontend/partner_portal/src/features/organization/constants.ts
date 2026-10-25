import type { OrganizationType } from "./types";

/** Which registration number an organization type has, besides the optional GSTIN. */
export type RegistrationNumber = "cin" | "llpin";

/** In the order shown on the form. */
export const ORGANIZATION_TYPES: readonly {
  value: OrganizationType;
  registrationNumber: RegistrationNumber | null;
}[] = [
  { value: "PRIVATE_LIMITED", registrationNumber: "cin" },
  { value: "PUBLIC_LIMITED", registrationNumber: "cin" },
  { value: "LLP", registrationNumber: "llpin" },
  { value: "PARTNERSHIP", registrationNumber: null },
  { value: "INDIVIDUAL", registrationNumber: null },
  { value: "OTHERS", registrationNumber: null },
];

/**
 * Formats of the Indian registration numbers, checked after upper-casing.
 * Mirrors registrationNumberPatterns in backend service/organization_service.go.
 */
export const REGISTRATION_NUMBER_PATTERNS = {
  cin: /^[LU]\d{5}[A-Z]{2}\d{4}[A-Z]{3}\d{6}$/,
  llpin: /^[A-Z]{3}-\d{4}$/,
  gstin: /^\d{2}[A-Z]{5}\d{4}[A-Z][1-9A-Z]Z[0-9A-Z]$/,
} as const;

/** Added to a website entered without one ("lanternpictures.in"). */
export const DEFAULT_WEBSITE_SCHEME = "https://";
