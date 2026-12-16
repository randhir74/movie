import { authContent } from "../content";
import { TermsAndPrivacyLinks } from "./legal-links";

/** "By continuing you agree to our Terms and Privacy Policy", at the foot of the login screen. */
export function LegalConsent() {
  return (
    <p className="mt-auto pt-10 text-center type-body-s text-fg-subtle">
      {authContent.legalConsent.beforeLinks}
      <TermsAndPrivacyLinks />
      {authContent.legalConsent.afterLinks}
    </p>
  );
}
