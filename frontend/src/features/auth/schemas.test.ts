import { describe, expect, it } from "vitest";

import { otpSchema, phoneSchema, signupFormSchema, toE164, toNationalNumber } from "./schemas";

describe("phoneSchema", () => {
  it.each(["9876543210", "98765 43210", "+91 98765 43210", "09876543210"])(
    "accepts %s",
    (input) => {
      expect(phoneSchema.parse(input)).toBe("9876543210");
    },
  );

  it.each(["98765 4321", "5876543210", "abc"])("rejects %s", (input) => {
    expect(phoneSchema.safeParse(input).success).toBe(false);
  });

  it("converts between national and E.164 formats", () => {
    expect(toE164("9876543210")).toBe("+919876543210");
    expect(toNationalNumber("+919876543210")).toBe("9876543210");
  });
});

describe("otpSchema", () => {
  it("requires exactly six digits, with no gaps", () => {
    expect(otpSchema.safeParse("123456").success).toBe(true);
    expect(otpSchema.safeParse("12345").success).toBe(false);
    expect(otpSchema.safeParse("12 456").success).toBe(false);
  });
});

describe("signupFormSchema", () => {
  const validValues = {
    firstName: "Ananya",
    lastName: "Krishnan",
    email: "",
    intents: ["invest"],
    hasAcceptedTerms: true,
  };

  it("accepts valid values with an empty email", () => {
    expect(signupFormSchema.safeParse(validValues).success).toBe(true);
  });

  it.each([
    ["an invalid email", { email: "nope" }],
    ["no intent", { intents: [] }],
    ["terms not accepted", { hasAcceptedTerms: false }],
    ["a blank first name", { firstName: "   " }],
  ])("rejects %s", (_description, override) => {
    expect(signupFormSchema.safeParse({ ...validValues, ...override }).success).toBe(false);
  });
});
