import { describe, expect, it } from "vitest";

import { MAX_VIDEO_BYTES } from "./constants";
import { validateVideoFile } from "./validate-video";

function fileOfBytes(size: number): File {
  // A File whose reported size we control, without allocating the bytes.
  const file = new File([], "clip.mp4", { type: "video/mp4" });
  Object.defineProperty(file, "size", { value: size });
  return file;
}

describe("validateVideoFile", () => {
  it("rejects a file over the hard limit", () => {
    expect(validateVideoFile(fileOfBytes(MAX_VIDEO_BYTES + 1))).toBe("too_large");
  });

  it("allows a file exactly at the limit", () => {
    expect(validateVideoFile(fileOfBytes(MAX_VIDEO_BYTES))).toBeNull();
  });

  it("allows a file under the limit", () => {
    expect(validateVideoFile(fileOfBytes(10 * 1024 * 1024))).toBeNull();
  });

  it("honours a custom limit", () => {
    expect(validateVideoFile(fileOfBytes(9), 8)).toBe("too_large");
    expect(validateVideoFile(fileOfBytes(8), 8)).toBeNull();
  });
});
