import { describe, expect, it } from "vitest";

import { signupFormSchema } from "./schemas";

describe("signupFormSchema", () => {
  const validValues = {
    firstName: "Ananya",
    lastName: "Krishnan",
    hasAcceptedTerms: true,
  };

  it("accepts valid values", () => {
    expect(signupFormSchema.safeParse(validValues).success).toBe(true);
  });

  it.each([
    ["a blank last name", { lastName: "" }],
    ["terms not accepted", { hasAcceptedTerms: false }],
    ["a blank first name", { firstName: "   " }],
  ])("rejects %s", (_description, override) => {
    expect(signupFormSchema.safeParse({ ...validValues, ...override }).success).toBe(false);
  });
});
