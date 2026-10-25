import path from "node:path";

import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

const sharedSource = path.resolve(import.meta.dirname, "shared/src");

/** One Vitest project per workspace package, each with that package's import aliases. */
function packageProject(packageDirectory: string) {
  return {
    plugins: [react()],
    resolve: {
      alias: {
        "@filmxfund/shared": sharedSource,
        "@": path.resolve(import.meta.dirname, packageDirectory, "src"),
      },
    },
    test: {
      name: packageDirectory,
      root: packageDirectory,
      environment: "jsdom",
      setupFiles: [path.join(sharedSource, "test/setup.ts")],
      include: ["src/**/*.test.{ts,tsx}"],
      css: false,
      passWithNoTests: true,
    },
  };
}

export default defineConfig({
  test: {
    projects: ["shared", "investor_portal", "partner_portal"].map(packageProject),
  },
});
