import { describe, expect, it } from "vitest";

import { authContent } from "@filmxfund/shared/features/auth/content";
import { ApiError } from "@filmxfund/shared/lib/api/client";

import { organizationContent } from "./content";
import { getOrganizationSaveError } from "./errors";

describe("getOrganizationSaveError", () => {
  it("puts a duplicate registration number on its field", () => {
    const error = new ApiError(409, "value already used by another organization: gstin", {
      field: "gstin",
    });
    expect(getOrganizationSaveError(error)).toEqual({
      field: "gstin",
      message: organizationContent.errors.duplicate("GSTIN"),
    });
  });

  it.each([
    [422, organizationContent.errors.invalid],
    [401, organizationContent.errors.sessionExpired],
    [500, authContent.errors.generic],
  ])("maps %i to a form-level message", (status, message) => {
    expect(getOrganizationSaveError(new ApiError(status, "x"))).toEqual({ field: null, message });
  });
});
