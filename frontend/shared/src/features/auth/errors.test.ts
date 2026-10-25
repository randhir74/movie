import { describe, expect, it } from "vitest";

import { ApiError } from "@filmxfund/shared/lib/api/client";

import { authContent } from "./content";
import { getResendWaitSeconds, getVerifyOtpErrorMessage } from "./errors";

describe("getVerifyOtpErrorMessage", () => {
  it("reports attempts left for a wrong code", () => {
    const error = new ApiError(401, "invalid otp", { error: "invalid otp", attempts_remaining: 2 });
    expect(getVerifyOtpErrorMessage(error)).toBe(authContent.errors.otpIncorrect(2));
  });

  it("asks for a new code when the code is expired or locked", () => {
    const error = new ApiError(401, "otp expired", { error: "otp expired" });
    expect(getVerifyOtpErrorMessage(error)).toBe(authContent.errors.otpExpired);
  });

  it("falls back to a generic message for unexpected errors", () => {
    expect(getVerifyOtpErrorMessage(new Error("network"))).toBe(authContent.errors.generic);
  });
});

describe("getResendWaitSeconds", () => {
  it("reads the wait from a 429 response", () => {
    const error = new ApiError(429, "wait", { error: "wait", resend_in: 17 });
    expect(getResendWaitSeconds(error)).toBe(17);
  });

  it("ignores other statuses", () => {
    expect(getResendWaitSeconds(new ApiError(500, "boom"))).toBeUndefined();
  });
});
