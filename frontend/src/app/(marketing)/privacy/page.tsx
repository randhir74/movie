import type { Metadata } from "next";

import { PagePlaceholder } from "@/components/layout/page-placeholder";
import { siteConfig } from "@/config/site";

const { label } = siteConfig.legalLinks.privacy;

export const metadata: Metadata = { title: label };

export default function LegalPage() {
  return <PagePlaceholder title={label} />;
}
