import { Suspense } from "react";

import { PagePlaceholder } from "@filmxfund/shared/components/layout/page-placeholder";

import { portalContent } from "@/content/portal-content";
import { OrganizationReminder } from "@/features/organization/components/organization-reminder";

const { title, note } = portalContent.dashboard;

export default function PartnerDashboardPage() {
  return (
    <>
      <div className="page-container pt-8">
        <Suspense>
          <OrganizationReminder />
        </Suspense>
      </div>
      <PagePlaceholder title={title} note={note} />
    </>
  );
}
