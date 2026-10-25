import { PagePlaceholder } from "@filmxfund/shared/components/layout/page-placeholder";

import { portalContent } from "@/content/portal-content";

const { title, note } = portalContent.dashboard;

export default function PartnerDashboardPage() {
  return <PagePlaceholder title={title} note={note} />;
}
