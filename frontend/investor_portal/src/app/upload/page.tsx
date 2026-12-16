import type { Metadata } from "next";
import { Suspense } from "react";

import { UploadGate } from "@/features/posts/components/upload-gate";
import { postsContent } from "@/features/posts/content";

export const metadata: Metadata = { title: postsContent.upload.title };

export default function UploadPage() {
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <UploadGate />
    </Suspense>
  );
}
