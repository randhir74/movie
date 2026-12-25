import { COMPRESS_FLOOR_BYTES, DEFAULT_TARGET } from "./constants";
import { PassthroughCompression } from "./passthrough-compression";
import { selectCompressionStrategy } from "./select-strategy";
import type {
  CompressionOutcome,
  CompressionResult,
  CompressTarget,
  VideoCompressionStrategy,
} from "./types";

export interface PrepareVideoDeps {
  /** Real compressors, best first; passthrough is always the fallback. Injectable for tests. */
  strategies?: VideoCompressionStrategy[];
  target?: CompressTarget;
  floorBytes?: number;
  signal?: AbortSignal;
}

/**
 * The strategies tried in order. Slice 2 prepends `WebCodecsCompression` so it
 * is chosen over passthrough where the browser supports it.
 */
const defaultStrategies: VideoCompressionStrategy[] = [new PassthroughCompression()];

/**
 * Produces an upload-ready file, always. Compression is best-effort: a file
 * below the floor, a browser with no real compressor, an output that isn't
 * smaller, or a compression error all fall back to the original file. This
 * function never rejects, so the caller needs no try/catch around it.
 */
export async function prepareVideoForUpload(
  input: File,
  deps: PrepareVideoDeps = {},
): Promise<CompressionResult> {
  const floorBytes = deps.floorBytes ?? COMPRESS_FLOOR_BYTES;
  const strategies = deps.strategies ?? defaultStrategies;

  if (input.size < floorBytes) {
    return keepOriginal(input, "skipped_small");
  }

  const strategy = selectCompressionStrategy(strategies);
  if (strategy.name === "passthrough") {
    return keepOriginal(input, "skipped_unsupported");
  }

  try {
    const output = await strategy.compress(input, deps.target ?? DEFAULT_TARGET, deps.signal);
    if (output.size >= input.size) {
      return keepOriginal(input, "kept_original_larger");
    }
    return {
      file: output,
      outcome: "compressed",
      originalBytes: input.size,
      outputBytes: output.size,
    };
  } catch (error) {
    console.warn("Video compression failed; uploading the original.", error);
    return keepOriginal(input, "failed_fallback");
  }
}

function keepOriginal(input: File, outcome: CompressionOutcome): CompressionResult {
  return { file: input, outcome, originalBytes: input.size, outputBytes: input.size };
}
