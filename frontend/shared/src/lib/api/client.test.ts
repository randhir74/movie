import { describe, expect, it } from "vitest";

import { ApiError, parseResponse } from "./client";

describe("parseResponse", () => {
  it("returns JSON for 2xx", async () => {
    const response = new Response(JSON.stringify({ is_new_user: true }), { status: 200 });
    await expect(parseResponse(response)).resolves.toEqual({ is_new_user: true });
  });

  it("throws ApiError with the backend's error message", async () => {
    const response = new Response(JSON.stringify({ error: "invalid otp" }), { status: 401 });
    const error = await parseResponse(response).catch((caught: unknown) => caught);
    expect(error).toBeInstanceOf(ApiError);
    expect(error).toMatchObject({ status: 401, message: "invalid otp", isUnauthorized: true });
  });

  it("keeps extra response fields readable", async () => {
    const response = new Response(JSON.stringify({ error: "invalid otp", attempts_remaining: 2 }), {
      status: 401,
    });
    const error = (await parseResponse(response).catch((caught: unknown) => caught)) as ApiError;
    expect(error.numberField("attempts_remaining")).toBe(2);
    expect(error.numberField("resend_in")).toBeUndefined();
    expect(error.stringField("attempts_remaining")).toBeUndefined();
  });

  it("falls back to a generic message when the body isn't the expected shape", async () => {
    const response = new Response("", { status: 502 });
    await expect(parseResponse(response)).rejects.toMatchObject({ status: 502 });
  });
});
