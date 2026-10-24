import { LegalPage, legalPageMetadata } from "@filmxfund/shared/components/layout/legal-page";

export const metadata = legalPageMetadata("riskDisclosure");

export default function RiskDisclosurePage() {
  return <LegalPage document="riskDisclosure" />;
}
