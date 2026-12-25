import { describe, expect, it } from "vitest";

import { ApiError } from "@filmxfund/shared/lib/api/client";

import { postsContent } from "./content";
import { uploadErrorMessage } from "./errors";

describe("uploadErrorMessage", () => {
  it("returns the generic failure message for any error", () => {
    expect(uploadErrorMessage(new ApiError(500, "boom"))).toBe(postsContent.upload.failed);
    expect(uploadErrorMessage(new Error("network down"))).toBe(postsContent.upload.failed);
  });
});
