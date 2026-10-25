import { Suspense } from "react";

import { SessionGate } from "@filmxfund/shared/features/auth/components/session-gate";

import { PORTAL } from "@/config/portal";

// Authenticated partner portal. App shell (sidebar / top bar) goes here.
export default function DashboardLayout({ children }: LayoutProps<"/dashboard">) {
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <SessionGate portal={PORTAL}>{children}</SessionGate>
    </Suspense>
  );
}
