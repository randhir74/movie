// @ts-check
/**
 * Runs after `next build` in a portal app (its build script). Next's standalone
 * server doesn't include the static assets, so copy .next/static and public next
 * to it; the standalone folder can then be run, or deployed, on its own.
 */
import { cpSync, existsSync } from "node:fs";
import path from "node:path";

const appDirectory = process.cwd();
const appName = path.basename(appDirectory);
const standaloneAppDirectory = path.join(appDirectory, ".next", "standalone", appName);

const assetDirectories = [
  { from: path.join(".next", "static"), to: path.join(".next", "static") },
  { from: "public", to: "public" },
];

for (const { from, to } of assetDirectories) {
  const source = path.join(appDirectory, from);
  if (existsSync(source)) {
    cpSync(source, path.join(standaloneAppDirectory, to), { recursive: true });
  }
}
