/** How many bytes have reached the server, out of the total. */
export interface UploadProgress {
  bytesUploaded: number;
  bytesTotal: number;
}

export interface StartUploadParams {
  file: File;
  /** Called as bytes are durably stored (for the progress bar). */
  onProgress: (progress: UploadProgress) => void;
  /** Called once the whole file is stored; `uploadId` identifies the session to finalize. */
  onSuccess: (uploadId: string) => void;
  /** Called on a non-recoverable failure (after the uploader's own retries). */
  onError: (error: Error) => void;
}

/** A running upload the caller can cancel (e.g. on unmount or a Cancel button). */
export interface UploadHandle {
  abort: () => void;
}

/**
 * A resumable video uploader. `tus-js-client` backs it today (chunking, resume,
 * retry, progress); an Uppy or direct-to-R2 implementation can replace it
 * without changing any caller, because callers depend only on this interface.
 */
export interface ResumableUploader {
  /** Whether the current environment can run resumable uploads at all. */
  isSupported: () => boolean;
  start: (params: StartUploadParams) => UploadHandle;
}
