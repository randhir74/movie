// @ts-check
/**
 * Next.js config shared by the apps; each app's next.config.ts calls
 * this. Plain JS so Next can load it from outside the app without compiling it.
 */
import path from "node:path";
import { fileURLToPath } from "node:url";

/** The frontend workspace root (where pnpm-lock.yaml lives). */
const workspaceRoot = path.join(path.dirname(fileURLToPath(import.meta.url)), "..");

const securityHeaders = [
  { key: "X-Content-Type-Options", value: "nosniff" },
  { key: "X-Frame-Options", value: "DENY" },
  { key: "Referrer-Policy", value: "strict-origin-when-cross-origin" },
  { key: "Permissions-Policy", value: "camera=(), microphone=(), geolocation=()" },
];

/** @returns {import("next").NextConfig} */
export function createNextConfig() {
  // Server-only: the Go API. The browser never calls it directly — requests go to
  // same-origin /api/* and are rewritten here, so the HttpOnly session cookie set
  // by the backend is first-party and no CORS setup is needed.
  const backendUrl = process.env.BACKEND_URL ?? "http://localhost:8080";

  return {
    output: "standalone",
    // Shared code lives outside the app folder, so trace and resolve from the workspace root.
    outputFileTracingRoot: workspaceRoot,
    poweredByHeader: false,
    experimental: {
      // Keeps Next.js on releases that fix published security advisories.
      agentUpgrade: "security",
    },
    cacheComponents: true,
    partialPrefetching: true,
    turbopack: {
      root: workspaceRoot,
      rules: {
        "*.css": {
          loaders: ["@tailwindcss/turbopack"],
          as: "*.css",
        },
      },
    },
    async rewrites() {
      return [{ source: "/api/:path*", destination: `${backendUrl}/api/:path*` }];
    },
    async headers() {
      return [{ source: "/:path*", headers: securityHeaders }];
    },
  };
}
