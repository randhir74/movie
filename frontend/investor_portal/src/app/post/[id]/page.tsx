import type { Metadata } from "next";
import { Suspense } from "react";

import { WatchGate } from "@/features/posts/components/watch-gate";

export const metadata: Metadata = { title: "Post" };

export default async function PostPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <WatchGate id={id} />
    </Suspense>
  );
}
