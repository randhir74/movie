import { describe, expect, it } from "vitest";

import { uploadIdFromUrl } from "./upload-url";

describe("uploadIdFromUrl", () => {
  it("returns the last path segment", () => {
    expect(uploadIdFromUrl("/api/uploads/9b1f-abc")).toBe("9b1f-abc");
  });

  it("ignores a trailing slash", () => {
    expect(uploadIdFromUrl("/api/uploads/9b1f-abc/")).toBe("9b1f-abc");
  });

  it("works with an absolute URL", () => {
    expect(uploadIdFromUrl("http://localhost:8080/api/uploads/xyz")).toBe("xyz");
  });

  it("returns empty string for null or empty", () => {
    expect(uploadIdFromUrl(null)).toBe("");
    expect(uploadIdFromUrl("")).toBe("");
  });
});
