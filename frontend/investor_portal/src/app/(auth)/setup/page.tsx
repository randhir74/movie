import type { Metadata } from "next";
import { Suspense } from "react";

import { SetupGate } from "@/features/profile/components/setup-gate";
import { profileContent } from "@/features/profile/content";

export const metadata: Metadata = { title: profileContent.setup.title };

export default function SetupPage() {
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <SetupGate />
    </Suspense>
  );
}
