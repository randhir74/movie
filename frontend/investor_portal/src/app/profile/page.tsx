import type { Metadata } from "next";
import { Suspense } from "react";

import { ProfilePageGate } from "@/features/profile/components/profile-page-gate";
import { siteContent } from "@/content/site-content";

export const metadata: Metadata = { title: siteContent.pageTitles.profile };

export default function ProfilePage() {
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <ProfilePageGate />
    </Suspense>
  );
}
