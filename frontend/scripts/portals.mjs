// @ts-check
/**
 * Runs a task for the portal apps listed in portals.config.mjs.
 *
 *   node scripts/portals.mjs <dev|build|start> [portal ...]
 *
 * With no portal names, the task runs for every portal. Several portals run at
 * once, each line of output prefixed with the portal's name. Ctrl+C stops them
 * all, and so does any one of them failing.
 */
import { spawn } from "node:child_process";
import { existsSync } from "node:fs";
import path from "node:path";
import readline from "node:readline";
import { fileURLToPath } from "node:url";

import portals from "../portals.config.mjs";

const workspaceRoot = path.join(path.dirname(fileURLToPath(import.meta.url)), "..");

/** How to run each task for one portal. */
const tasks = {
  dev: (portalName) => ({ command: "pnpm", args: ["--filter", portalName, "dev"] }),
  build: (portalName) => ({ command: "pnpm", args: ["--filter", portalName, "build"] }),
  start: (portalName) => {
    const serverPath = standaloneServerPath(portalName);
    if (!existsSync(serverPath)) {
      fail(`${portalName} isn't built yet. Run "pnpm build ${portalName}" first.`);
    }
    return { command: "node", args: [serverPath] };
  },
};

/** Next's standalone output mirrors the workspace layout: <app>/.next/standalone/<app>/server.js. */
function standaloneServerPath(portalName) {
  return path.join(workspaceRoot, portalName, ".next", "standalone", portalName, "server.js");
}

function fail(message) {
  console.error(message);
  process.exit(1);
}

function parseArguments() {
  const [taskName, ...requestedPortals] = process.argv.slice(2);
  if (!taskName || !(taskName in tasks)) {
    fail(`Usage: pnpm <${Object.keys(tasks).join("|")}> [${Object.keys(portals).join(" ")}]`);
  }
  const unknownPortals = requestedPortals.filter((portalName) => !(portalName in portals));
  if (unknownPortals.length > 0) {
    fail(
      `Unknown portal: ${unknownPortals.join(", ")}. Configured: ${Object.keys(portals).join(", ")}.`,
    );
  }
  const portalNames = requestedPortals.length > 0 ? requestedPortals : Object.keys(portals);
  return { taskName, portalNames };
}

/** Copies a stream to the console line by line, each line prefixed with `label`. Blank lines are dropped. */
function pipeWithLabel(stream, output, label) {
  readline.createInterface({ input: stream }).on("line", (line) => {
    if (line.trim() !== "") output.write(`${label} ${line}\n`);
  });
}

function runTask(taskName, portalNames) {
  const labelWidth = Math.max(...portalNames.map((portalName) => portalName.length));
  /** @type {import("node:child_process").ChildProcess[]} */
  const children = [];
  let runningCount = portalNames.length;
  let exitCode = 0;

  const stopAll = () => children.forEach((child) => child.kill("SIGTERM"));
  process.on("SIGINT", stopAll);
  process.on("SIGTERM", stopAll);

  for (const portalName of portalNames) {
    const { port } = portals[portalName];
    const { command, args } = tasks[taskName](portalName);
    const label = `[${portalName.padEnd(labelWidth)}]`;
    if (taskName !== "build") console.log(`${label} http://localhost:${port}`);

    const child = spawn(command, args, {
      cwd: workspaceRoot,
      env: { ...process.env, PORT: String(port) },
      stdio: ["ignore", "pipe", "pipe"],
    });
    children.push(child);
    pipeWithLabel(child.stdout, process.stdout, label);
    pipeWithLabel(child.stderr, process.stderr, label);

    child.on("exit", (code, signal) => {
      runningCount -= 1;
      if (code !== 0 && signal === null) {
        exitCode = code ?? 1;
        // One portal failing stops the rest, so a broken build or crashed server isn't missed.
        stopAll();
      }
      if (runningCount === 0) process.exit(exitCode);
    });
  }
}

const { taskName, portalNames } = parseArguments();
runTask(taskName, portalNames);
