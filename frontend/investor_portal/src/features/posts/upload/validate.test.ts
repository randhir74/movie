import { describe, expect, it } from "vitest";

import { MAX_PHOTO_BYTES, MAX_VIDEO_BYTES } from "../constants";
import { checkMediaFile, mediaKind } from "./validate";

function fileOfType(type: string, size: number): File {
  const file = new File(["x"], "f", { type });
  Object.defineProperty(file, "size", { value: size });
  return file;
}

describe("mediaKind", () => {
  it("classifies images and videos, rejects others", () => {
    expect(mediaKind(fileOfType("image/jpeg", 1))).toBe("photo");
    expect(mediaKind(fileOfType("video/mp4", 1))).toBe("video");
    expect(mediaKind(fileOfType("application/pdf", 1))).toBeNull();
  });
});

describe("checkMediaFile", () => {
  it("accepts a photo under the photo limit", () => {
    expect(checkMediaFile(fileOfType("image/png", MAX_PHOTO_BYTES))).toEqual({ kind: "photo" });
  });
  it("rejects a photo over the photo limit", () => {
    expect(checkMediaFile(fileOfType("image/png", MAX_PHOTO_BYTES + 1))).toEqual({
      error: "too_large",
    });
  });
  it("accepts a video under the video limit, rejects over", () => {
    expect(checkMediaFile(fileOfType("video/mp4", MAX_VIDEO_BYTES))).toEqual({ kind: "video" });
    expect(checkMediaFile(fileOfType("video/mp4", MAX_VIDEO_BYTES + 1))).toEqual({
      error: "too_large",
    });
  });
  it("rejects an unsupported type", () => {
    expect(checkMediaFile(fileOfType("text/plain", 1))).toEqual({ error: "unsupported_type" });
  });
});
