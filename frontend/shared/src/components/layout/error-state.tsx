"use client";

import { Button } from "@filmxfund/shared/components/ui/button";
import { appContent } from "@filmxfund/shared/content/app-content";

const content = appContent.error;

export interface ErrorStateProps {
  onRetry: () => void;
}

/** Body of each app's error boundary (app/error.tsx). */
export function ErrorState({ onRetry }: ErrorStateProps) {
  return (
    <main className="page-container flex flex-1 flex-col items-start justify-center gap-6 section-y">
      <h1 className="type-h1">{content.title}</h1>
      <p className="type-body text-fg-muted">{content.description}</p>
      <Button onClick={onRetry}>{content.action}</Button>
    </main>
  );
}
