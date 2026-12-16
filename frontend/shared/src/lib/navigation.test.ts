import { describe, expect, it } from "vitest";

import { getSafeRedirectPath, withRedirectParam } from "./navigation";

const FALLBACK = "/profile";

describe("getSafeRedirectPath", () => {
  it.each(["/profile", "/profile/edit?tab=1"])("allows same-site path %s", (path) => {
    expect(getSafeRedirectPath(path, FALLBACK)).toBe(path);
  });

  it.each([null, "", "https://evil.example", "//evil.example", "/\\evil.example", "films"])(
    "rejects %s",
    (candidate) => {
      expect(getSafeRedirectPath(candidate, FALLBACK)).toBe(FALLBACK);
    },
  );
});

describe("withRedirectParam", () => {
  it("encodes the return path", () => {
    expect(withRedirectParam("/signup", "next", "/films?genre=drama")).toBe(
      "/signup?next=%2Ffilms%3Fgenre%3Ddrama",
    );
  });
});
