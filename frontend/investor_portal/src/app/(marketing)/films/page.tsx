import type { Metadata } from "next";

import { PagePlaceholder } from "@filmxfund/shared/components/layout/page-placeholder";

export const metadata: Metadata = { title: "Explore films" };

export default function ExploreFilmsPage() {
  return <PagePlaceholder title="Explore films" note="Search, filters and the poster grid." />;
}
