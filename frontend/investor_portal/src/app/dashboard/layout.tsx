import { Suspense } from "react";

import { SessionGate } from "@/features/auth/components/session-gate";

// Authenticated investor portal. App shell (sidebar / top bar) goes here.
export default function InvestorLayout({ children }: LayoutProps<"/investor">) {
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <SessionGate portal="investor">{children}</SessionGate>
    </Suspense>
  );
}
