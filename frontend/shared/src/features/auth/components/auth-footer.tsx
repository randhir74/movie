import Link from "next/link";

import { CurrentYear } from "@filmxfund/shared/components/layout/current-year";
import { siteConfig } from "@filmxfund/shared/config/site";

import { authContent } from "../content";

const { footer } = authContent;

/** Copyright line and legal links under the auth form. */
export function AuthFooter() {
  return (
    <footer className="flex flex-col gap-4 border-t border-line pt-6 type-label-s text-fg-subtle sm:flex-row sm:items-center sm:justify-between">
      <p>
        © <CurrentYear /> {footer.copyrightHolder}. {footer.allRightsReserved}
      </p>
      <nav aria-label={footer.legalNavigationLabel}>
        <ul className="flex flex-wrap gap-x-6 gap-y-2">
          {Object.values(siteConfig.legalLinks).map((legalLink) => (
            <li key={legalLink.href}>
              <Link href={legalLink.href} className="transition-colors hover:text-fg">
                {legalLink.label}
              </Link>
            </li>
          ))}
        </ul>
      </nav>
    </footer>
  );
}
