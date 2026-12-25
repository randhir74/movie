/**
 * Client-side video compression contract. Web only; iOS/Android compress
 * natively in their own apps. No DB and no HTTP payload — these types describe
 * what happens in the browser before the existing `POST /posts` upload.
 */

/** What `prepareVideoForUpload` did with a chosen file. */
export type CompressionOutcome =
  | "compressed" // a strategy produced a smaller file
  | "skipped_small" // below the floor; not worth compressing
  | "skipped_unsupported" // no real strategy in this browser
  | "kept_original_larger" // output was not smaller; original kept
  | "failed_fallback"; // strategy threw; original kept

/** The encode target — matches the server's ≤720p re-encode so quality isn't lost twice. */
export interface CompressTarget {
  maxWidth: number;
  maxHeight: number;
  videoBitrateBitsPerSecond: number;
  mimeType: string;
}

/** The result of preparing a file: an upload-ready File plus why. */
export interface CompressionResult {
  /** Either the compressed file or the original — always safe to upload. */
  file: File;
  outcome: CompressionOutcome;
  originalBytes: number;
  outputBytes: number;
}

/**
 * One way to compress a video in the browser. Implementations are chosen at
 * runtime by `selectCompressionStrategy` based on `isSupported()`.
 */
export interface VideoCompressionStrategy {
  readonly name: string;
  /** Cheap, synchronous capability probe. */
  isSupported(): boolean;
  /** Returns a compressed file, or throws so the caller can fall back. */
  compress(input: File, target: CompressTarget, signal?: AbortSignal): Promise<File>;
}
