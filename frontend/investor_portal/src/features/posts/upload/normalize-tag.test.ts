import { describe, expect, it } from "vitest";

import { MAX_TAG_LENGTH } from "../constants";
import { normalizeTag } from "./normalize-tag";

describe("normalizeTag (mirrors the Go normalizer)", () => {
  it("strips a leading hash and lowercases", () => {
    expect(normalizeTag("#Noir")).toBe("noir");
  });
  it("reduces spaces and punctuation to a single dash", () => {
    expect(normalizeTag("  #Short Film!! ")).toBe("short-film");
  });
  it("collapses underscores and repeats", () => {
    expect(normalizeTag("Color___Grade")).toBe("color-grade");
  });
  it("collapses and trims user hyphens", () => {
    expect(normalizeTag("--on--set--")).toBe("on-set");
  });
  it("keeps digits", () => {
    expect(normalizeTag("Super8")).toBe("super8");
  });
  it("drops empty, whitespace, symbol-only and lone hash", () => {
    expect(normalizeTag("   ")).toBe("");
    expect(normalizeTag("!!!")).toBe("");
    expect(normalizeTag("#")).toBe("");
  });
  it("drops over-length, keeps exactly max", () => {
    expect(normalizeTag("a".repeat(MAX_TAG_LENGTH + 1))).toBe("");
    expect(normalizeTag("a".repeat(MAX_TAG_LENGTH))).toBe("a".repeat(MAX_TAG_LENGTH));
  });
});
