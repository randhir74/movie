import { Suspense } from "react";

import { InvestorSessionGate } from "@/features/signup/components/investor-session-gate";

// Authenticated investor portal. App shell (sidebar / top bar) goes here.
export default function DashboardLayout({ children }: LayoutProps<"/dashboard">) {
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <InvestorSessionGate>{children}</InvestorSessionGate>
    </Suspense>
  );
}
