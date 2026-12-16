import { Plus, UserRound } from "lucide-react";
import Link from "next/link";

import { Logo } from "@filmxfund/shared/components/brand/logo";
import { routes } from "@filmxfund/shared/config/routes";

import { profileContent } from "../content";
import { SettingsMenu } from "./settings-menu";

/** Sticky top bar of the signed-in pages: italic wordmark, settings and a link to the profile. */
export function AppHeader() {
  return (
    <header className="sticky top-0 z-20 bg-canvas/80 shadow-lg shadow-black/25 backdrop-blur-xl">
      <div className="page-container">
        <div className="mx-auto flex h-16 w-full max-w-form items-center justify-between gap-4">
          <Logo variant="header" />
          <div className="flex items-center gap-2">
            <Link
              href={routes.upload}
              aria-label="New post"
              className="grid size-11 place-items-center rounded-full border border-line text-fg transition-colors hover:border-gold hover:text-gold"
            >
              <Plus aria-hidden className="size-5" />
            </Link>
            <SettingsMenu />
            <Link
              href={routes.profile}
              aria-label={profileContent.profile.myProfile}
              className="grid size-11 place-items-center rounded-full bg-gold text-on-gold"
            >
              <UserRound aria-hidden className="size-4" />
            </Link>
          </div>
        </div>
      </div>
    </header>
  );
}
