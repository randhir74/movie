import type { Metadata } from "next";
import { Suspense } from "react";

import { WatchGate } from "@/features/posts/components/watch-gate";

export const metadata: Metadata = { title: "Post" };

export default function PostPage({ params }: { params: Promise<{ id: string }> }) {
  // Await params inside the Suspense boundary (not here in the page body), so this
  // request-time data access doesn't block prerendering the route shell.
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <WatchGate params={params} />
    </Suspense>
  );
}
