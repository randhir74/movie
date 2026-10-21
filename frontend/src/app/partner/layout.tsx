import { Suspense } from "react";

import { SessionGate } from "@/features/auth/components/session-gate";

// Authenticated partner portal. App shell (sidebar / top bar) goes here.
export default function PartnerLayout({ children }: LayoutProps<"/partner">) {
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <SessionGate portal="partner">{children}</SessionGate>
    </Suspense>
  );
}
