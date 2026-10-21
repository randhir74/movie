"use client";

import { Button } from "@/components/ui/button";
import { appContent } from "@/content/app-content";

const content = appContent.error;

export default function Error({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return (
    <main className="page-container flex flex-1 flex-col items-start justify-center gap-6 section-y">
      <h1 className="type-h1">{content.title}</h1>
      <p className="type-body text-fg-muted">{content.description}</p>
      <Button onClick={reset}>{content.action}</Button>
    </main>
  );
}
