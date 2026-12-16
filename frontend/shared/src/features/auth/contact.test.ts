import { describe, expect, it } from "vitest";

import { DEFAULT_PHONE_COUNTRY } from "./constants";
import { emailContact, phoneContact } from "./contact";

describe("login contacts", () => {
  it("sends a phone number in E.164 and shows it grouped", () => {
    expect(phoneContact("9876543210", DEFAULT_PHONE_COUNTRY)).toEqual({
      type: "phone",
      enteredValue: "9876543210",
      countryCode: "IN",
      request: { phone_number: "+919876543210" },
      displayValue: "+91 98765 43210",
    });
  });

  it("sends an email as entered", () => {
    expect(emailContact("studio@example.com").request).toEqual({ email: "studio@example.com" });
  });
});
