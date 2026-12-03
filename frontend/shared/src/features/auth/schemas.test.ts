import { describe, expect, it } from "vitest";

import { DEFAULT_PHONE_COUNTRY } from "./constants";
import { emailSchema, otpSchema, phoneFormSchema, toE164 } from "./schemas";

const india = DEFAULT_PHONE_COUNTRY;

describe("phoneFormSchema", () => {
  it.each(["9876543210", "98765 43210", "+91 98765 43210", "09876543210"])(
    "accepts %s",
    (input) => {
      expect(phoneFormSchema.parse({ countryCode: india.code, phone: input }).phone).toBe(
        "9876543210",
      );
    },
  );

  it.each(["98765 4321", "5876543210", "abc"])("rejects %s", (input) => {
    expect(phoneFormSchema.safeParse({ countryCode: india.code, phone: input }).success).toBe(
      false,
    );
  });

  it("converts national digits to E.164", () => {
    expect(toE164("9876543210", india)).toBe("+919876543210");
  });
});

describe("otpSchema", () => {
  it("requires exactly six digits, with no gaps", () => {
    expect(otpSchema.safeParse("123456").success).toBe(true);
    expect(otpSchema.safeParse("12345").success).toBe(false);
    expect(otpSchema.safeParse("12 456").success).toBe(false);
  });
});

describe("emailSchema", () => {
  it("trims and lower-cases the email", () => {
    expect(emailSchema.parse("  Studio@Example.COM ")).toBe("studio@example.com");
  });

  it.each(["", "studio", "studio@", "@example.com"])("rejects %s", (input) => {
    expect(emailSchema.safeParse(input).success).toBe(false);
  });
});
