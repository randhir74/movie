import { PassthroughCompression } from "./passthrough-compression";
import type { VideoCompressionStrategy } from "./types";

/**
 * Picks the first strategy this browser supports. Capability only — the file's
 * size is the orchestrator's concern. Passthrough is always supported, so this
 * always returns a usable strategy even if the list is empty.
 */
export function selectCompressionStrategy(
  strategies: VideoCompressionStrategy[],
): VideoCompressionStrategy {
  return strategies.find((strategy) => strategy.isSupported()) ?? new PassthroughCompression();
}
