import { describe, expect, it } from "vitest";

import { PassthroughCompression } from "./passthrough-compression";

describe("PassthroughCompression", () => {
  const passthrough = new PassthroughCompression();

  it("is always supported", () => {
    expect(passthrough.isSupported()).toBe(true);
  });

  it("returns the exact input file unchanged", async () => {
    const input = new File(["abc"], "clip.mp4", { type: "video/mp4" });
    await expect(passthrough.compress(input)).resolves.toBe(input);
  });
});
