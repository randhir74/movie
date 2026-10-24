import { LegalPage, legalPageMetadata } from "@filmxfund/shared/components/layout/legal-page";

export const metadata = legalPageMetadata("terms");

export default function TermsPage() {
  return <LegalPage document="terms" />;
}
