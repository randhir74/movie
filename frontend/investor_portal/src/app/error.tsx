"use client";

import { ErrorState } from "@filmxfund/shared/components/layout/error-state";

export default function Error({
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  return <ErrorState onRetry={reset} />;
}
