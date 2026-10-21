import type { Metadata } from "next";

import { PagePlaceholder } from "@/components/layout/page-placeholder";
import { siteConfig } from "@/config/site";

const { label } = siteConfig.legalLinks.riskDisclosure;

export const metadata: Metadata = { title: label };

export default function LegalPage() {
  return <PagePlaceholder title={label} />;
}
