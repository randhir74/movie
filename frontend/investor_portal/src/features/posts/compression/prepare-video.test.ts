import { describe, expect, it, vi } from "vitest";

import { PassthroughCompression } from "./passthrough-compression";
import { prepareVideoForUpload } from "./prepare-video";
import type { VideoCompressionStrategy } from "./types";

const FLOOR = 5 * 1024 * 1024;

function fileOfBytes(size: number, name = "clip.mp4"): File {
  const file = new File([], name, { type: "video/mp4" });
  Object.defineProperty(file, "size", { value: size });
  return file;
}

/** A real (non-passthrough) strategy whose compress behaviour the test controls. */
function fakeStrategy(compress: VideoCompressionStrategy["compress"]): VideoCompressionStrategy {
  return { name: "webcodecs", isSupported: () => true, compress };
}

describe("prepareVideoForUpload", () => {
  it("skips a file below the floor without calling any strategy", async () => {
    const compress = vi.fn();
    const result = await prepareVideoForUpload(fileOfBytes(FLOOR - 1), {
      strategies: [fakeStrategy(compress)],
      floorBytes: FLOOR,
    });
    expect(result.outcome).toBe("skipped_small");
    expect(compress).not.toHaveBeenCalled();
  });

  it("returns the compressed file when a strategy produces a smaller one", async () => {
    const input = fileOfBytes(20 * 1024 * 1024);
    const smaller = fileOfBytes(4 * 1024 * 1024, "clip.compressed.mp4");
    const result = await prepareVideoForUpload(input, {
      strategies: [fakeStrategy(async () => smaller)],
      floorBytes: FLOOR,
    });
    expect(result.outcome).toBe("compressed");
    expect(result.file).toBe(smaller);
    expect(result.outputBytes).toBe(smaller.size);
  });

  it("uploads the original when only passthrough is available", async () => {
    const input = fileOfBytes(20 * 1024 * 1024);
    const result = await prepareVideoForUpload(input, {
      strategies: [new PassthroughCompression()],
      floorBytes: FLOOR,
    });
    expect(result.outcome).toBe("skipped_unsupported");
    expect(result.file).toBe(input);
  });

  it("falls back to the original when compression throws (never rejects)", async () => {
    const input = fileOfBytes(20 * 1024 * 1024);
    const result = await prepareVideoForUpload(input, {
      strategies: [
        fakeStrategy(async () => {
          throw new Error("unsupported codec");
        }),
      ],
      floorBytes: FLOOR,
    });
    expect(result.outcome).toBe("failed_fallback");
    expect(result.file).toBe(input);
  });

  it("keeps the original when the output is not smaller", async () => {
    const input = fileOfBytes(20 * 1024 * 1024);
    const bigger = fileOfBytes(25 * 1024 * 1024);
    const result = await prepareVideoForUpload(input, {
      strategies: [fakeStrategy(async () => bigger)],
      floorBytes: FLOOR,
    });
    expect(result.outcome).toBe("kept_original_larger");
    expect(result.file).toBe(input);
  });

  it("falls back to the original when aborted", async () => {
    const input = fileOfBytes(20 * 1024 * 1024);
    const controller = new AbortController();
    controller.abort();
    const result = await prepareVideoForUpload(input, {
      strategies: [
        fakeStrategy(async (_file, _target, signal) => {
          if (signal?.aborted) throw new Error("aborted");
          return input;
        }),
      ],
      floorBytes: FLOOR,
      signal: controller.signal,
    });
    expect(result.outcome).toBe("failed_fallback");
    expect(result.file).toBe(input);
  });
});
