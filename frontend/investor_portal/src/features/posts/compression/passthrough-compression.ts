import type { VideoCompressionStrategy } from "./types";

/**
 * The always-available fallback: returns the file unchanged. Having it in the
 * strategy list means `selectCompressionStrategy` always resolves to something
 * usable, even on a browser with no real compressor. It ignores the target and
 * signal, so it takes only the file.
 */
export class PassthroughCompression implements VideoCompressionStrategy {
  readonly name = "passthrough";

  isSupported(): boolean {
    return true;
  }

  async compress(input: File): Promise<File> {
    return input;
  }
}
