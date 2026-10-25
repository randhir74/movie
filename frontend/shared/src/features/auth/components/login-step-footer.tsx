import { Info } from "lucide-react";

import { Notice } from "@filmxfund/shared/components/ui/notice";

import { authContent } from "../content";
import { TermsAndPrivacyLinks } from "./legal-links";

export interface LoginStepFooterProps {
  /** What happens when the contact has no account yet; differs per portal. */
  newUserNotice: string;
}

/** The new-user notice and legal consent under the first login step. */
export function LoginStepFooter({ newUserNotice }: LoginStepFooterProps) {
  return (
    <>
      <Notice icon={Info}>{newUserNotice}</Notice>

      <p className="text-center type-body-s text-fg-subtle">
        {authContent.legalConsent.beforeLinks}
        <TermsAndPrivacyLinks />
        {authContent.legalConsent.afterLinks}
      </p>
    </>
  );
}
