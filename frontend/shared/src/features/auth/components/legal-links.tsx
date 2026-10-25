import Link from "next/link";

import { siteConfig } from "@filmxfund/shared/config/site";

import { authContent } from "../content";

const { terms, privacy } = siteConfig.legalLinks;

/** "Terms of use and Privacy policy" as links, for use inside a consent sentence. */
export function TermsAndPrivacyLinks() {
  return (
    <>
      <Link href={terms.href} className="text-fg underline underline-offset-4 hover:text-gold">
        {terms.label}
      </Link>
      {authContent.linkSeparator}
      <Link href={privacy.href} className="text-fg underline underline-offset-4 hover:text-gold">
        {privacy.label}
      </Link>
    </>
  );
}
