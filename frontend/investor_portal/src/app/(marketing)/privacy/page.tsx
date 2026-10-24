import { LegalPage, legalPageMetadata } from "@filmxfund/shared/components/layout/legal-page";

export const metadata = legalPageMetadata("privacy");

export default function PrivacyPage() {
  return <LegalPage document="privacy" />;
}
