import { CircleHelp } from "lucide-react";

import { Logo } from "@filmxfund/shared/components/brand/logo";
import { siteConfig } from "@filmxfund/shared/config/site";

import { authContent } from "../content";

/** Logo (small screens only, where the brand panel is hidden) and the support link. */
export function AuthTopBar() {
  return (
    <div className="flex items-center justify-between gap-4">
      <Logo className="lg:invisible" />
      <a
        href={`mailto:${siteConfig.supportEmail}`}
        className="flex items-center gap-2 type-label text-fg-muted transition-colors hover:text-fg"
      >
        <CircleHelp aria-hidden className="size-4" />
        <span>
          <span className="hidden sm:inline">{authContent.topBar.helpPrefix} </span>
          {authContent.topBar.helpLink}
        </span>
      </a>
    </div>
  );
}
