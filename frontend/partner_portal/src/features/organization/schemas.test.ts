import { describe, expect, it } from "vitest";

import { organizationContent } from "./content";
import {
  createOrganizationFormSchema,
  toOrganizationFormValues,
  toUpdateOrganizationRequest,
  type OrganizationFormInput,
} from "./schemas";
import type { Organization } from "./types";

const emptyOrganization: Organization = {
  id: "org-1",
  partner_user_id: "partner-1",
  org_name: "",
  org_type: "",
  display_name: "",
  email: "studio@lanternpictures.in",
  cin: "",
  llpin: "",
  gstin: "",
  address: "",
  website: "",
  created_at: "2026-10-25T00:00:00Z",
  updated_at: "2026-10-25T00:00:00Z",
};

const formValues = (overrides: Partial<OrganizationFormInput>, saved = emptyOrganization) => ({
  ...toOrganizationFormValues(saved),
  ...overrides,
});

const parse = (overrides: Partial<OrganizationFormInput>, saved = emptyOrganization) =>
  createOrganizationFormSchema(saved).safeParse(formValues(overrides, saved));

describe("organization form schema", () => {
  it("accepts an empty form: every field is optional", () => {
    expect(parse({}).success).toBe(true);
  });

  it("upper-cases registration numbers and adds https to a bare website", () => {
    const result = parse({
      cin: " u12345mh2020ptc123456 ",
      gstin: "27abcde1234f1z5",
      website: "lanternpictures.in",
    });
    expect(result.data).toMatchObject({
      cin: "U12345MH2020PTC123456",
      gstin: "27ABCDE1234F1Z5",
      website: "https://lanternpictures.in",
    });
  });

  it.each([
    ["cin", "U12345", organizationContent.validation.cinInvalid],
    ["llpin", "AB-12345", organizationContent.validation.llpinInvalid],
    ["gstin", "27ABCDE1234F1X5", organizationContent.validation.gstinInvalid],
    ["website", "not a website", organizationContent.validation.websiteInvalid],
  ] as const)("rejects a malformed %s", (field, value, message) => {
    const result = parse({ [field]: value });
    expect(result.error?.issues[0]).toMatchObject({ path: [field], message });
  });

  it("won't empty a field that was saved before, unless it's the website", () => {
    const saved = { ...emptyOrganization, org_name: "Lantern Pictures", website: "https://a.in" };
    expect(parse({ orgName: "" }, saved).error?.issues[0]?.path).toEqual(["orgName"]);
    expect(parse({ website: "" }, saved).success).toBe(true);
  });

  it("ignores a saved CIN when the type no longer uses one", () => {
    const saved = {
      ...emptyOrganization,
      org_type: "PRIVATE_LIMITED",
      cin: "U12345MH2020PTC123456",
    } as const;
    expect(parse({ orgType: "LLP", cin: "" }, saved).success).toBe(true);
  });
});

describe("toUpdateOrganizationRequest", () => {
  const toRequest = (overrides: Partial<OrganizationFormInput>, saved = emptyOrganization) => {
    const values = createOrganizationFormSchema(saved).parse(formValues(overrides, saved));
    return toUpdateOrganizationRequest(values, saved);
  };

  it("sends only the fields that were filled in", () => {
    expect(toRequest({ orgName: "Lantern Pictures", orgType: "LLP", llpin: "aab-1234" })).toEqual({
      org_name: "Lantern Pictures",
      org_type: "LLP",
      llpin: "AAB-1234",
    });
  });

  it("sends nothing for an untouched form", () => {
    expect(toRequest({})).toEqual({});
  });

  it("leaves out the registration number of a type that isn't selected", () => {
    expect(toRequest({ orgType: "PARTNERSHIP", cin: "U12345MH2020PTC123456" })).toEqual({
      org_type: "PARTNERSHIP",
    });
  });

  it("leaves out unchanged values and sends a cleared website", () => {
    const saved = { ...emptyOrganization, org_name: "Lantern Pictures", website: "https://a.in" };
    expect(toRequest({ website: "" }, saved)).toEqual({ website: "" });
  });
});
