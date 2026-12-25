import * as tus from "tus-js-client";

import { UPLOAD_CHUNK_SIZE_BYTES, UPLOAD_ENDPOINT, UPLOAD_RETRY_DELAYS_MS } from "./constants";
import type { ResumableUploader, StartUploadParams, UploadHandle } from "./types";
import { uploadIdFromUrl } from "./upload-url";

/** A ResumableUploader backed by tus-js-client. */
export class TusResumableUploader implements ResumableUploader {
  isSupported(): boolean {
    return tus.isSupported;
  }

  start({ file, onProgress, onSuccess, onError }: StartUploadParams): UploadHandle {
    const upload = new tus.Upload(file, {
      endpoint: UPLOAD_ENDPOINT,
      chunkSize: UPLOAD_CHUNK_SIZE_BYTES,
      retryDelays: UPLOAD_RETRY_DELAYS_MS,
      metadata: {
        filename: file.name,
        filetype: file.type,
        // The server reads this to pick the size limit and the adopt path.
        mediatype: file.type.startsWith("image/") ? "photo" : "video",
      },
      removeFingerprintOnSuccess: true,
      onProgress: (bytesUploaded, bytesTotal) => onProgress({ bytesUploaded, bytesTotal }),
      onError: (error) => onError(error),
      onSuccess: () => {
        const uploadId = uploadIdFromUrl(upload.url);
        if (!uploadId) {
          onError(new Error("upload finished without a usable id"));
          return;
        }
        onSuccess(uploadId);
      },
    });

    // Resume an earlier attempt for the same file (e.g. after a drop or remount),
    // otherwise start fresh. A failure to look up previous uploads is non-fatal.
    upload
      .findPreviousUploads()
      .then((previous) => {
        if (previous.length > 0) {
          upload.resumeFromPreviousUpload(previous[0]);
        }
        upload.start();
      })
      .catch(() => upload.start());

    return { abort: () => void upload.abort() };
  }
}

/** The default uploader instance callers use. */
export const resumableUploader: ResumableUploader = new TusResumableUploader();
