import { describe, expect, it } from "vitest";

import { selectCompressionStrategy } from "./select-strategy";
import type { VideoCompressionStrategy } from "./types";

function strategy(name: string, supported: boolean): VideoCompressionStrategy {
  return {
    name,
    isSupported: () => supported,
    compress: async (input) => input,
  };
}

describe("selectCompressionStrategy", () => {
  it("picks the first supported strategy", () => {
    const chosen = selectCompressionStrategy([
      strategy("unsupported", false),
      strategy("webcodecs", true),
      strategy("passthrough", true),
    ]);
    expect(chosen.name).toBe("webcodecs");
  });

  it("falls back to passthrough when none are supported", () => {
    const chosen = selectCompressionStrategy([strategy("webcodecs", false)]);
    expect(chosen.name).toBe("passthrough");
  });

  it("falls back to passthrough for an empty list", () => {
    expect(selectCompressionStrategy([]).name).toBe("passthrough");
  });
});
