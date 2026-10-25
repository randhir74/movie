import type { Metadata } from "next";

import { siteConfig } from "@filmxfund/shared/config/site";

import { PagePlaceholder } from "./page-placeholder";

type LegalDocument = keyof typeof siteConfig.legalLinks;

/** Metadata for a legal page route: `export const metadata = legalPageMetadata("terms")`. */
export function legalPageMetadata(document: LegalDocument): Metadata {
  return { title: siteConfig.legalLinks[document].label };
}

export interface LegalPageProps {
  document: LegalDocument;
}

/** Legal documents are the same in every portal; each app routes to this. */
export function LegalPage({ document }: LegalPageProps) {
  return <PagePlaceholder title={siteConfig.legalLinks[document].label} />;
}
