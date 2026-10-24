import type { ReactNode } from "react";

import { AuthBrandPanel } from "./auth-brand-panel";
import { AuthFooter } from "./auth-footer";
import { AuthTopBar } from "./auth-top-bar";

export interface AuthLayoutProps {
  /** Small print under the brand panel's quote, specific to the portal. */
  brandNote: string;
  children: ReactNode;
}

/** Split layout for the auth screens: brand panel (desktop) + form column. */
export function AuthLayout({ brandNote, children }: AuthLayoutProps) {
  return (
    <div className="flex min-h-dvh flex-1">
      <AuthBrandPanel note={brandNote} className="hidden lg:flex lg:w-5/12" />
      <div className="page-container flex flex-1 flex-col py-8">
        <AuthTopBar />
        <main className="flex flex-1 items-center justify-center py-12">
          <div className="w-full max-w-form">{children}</div>
        </main>
        <AuthFooter />
      </div>
    </div>
  );
}
