import type { Metadata } from "next";
import { Suspense } from "react";

import { OrganizationSetupGate } from "@/features/organization/components/organization-setup-gate";
import { organizationContent } from "@/features/organization/content";

export const metadata: Metadata = { title: organizationContent.setup.metadataTitle };

export default function OrganizationSetupPage() {
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <OrganizationSetupGate />
    </Suspense>
  );
}
