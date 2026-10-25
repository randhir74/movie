import { Logo } from "@filmxfund/shared/components/brand/logo";
import { AuthFooter } from "@filmxfund/shared/features/auth/components/auth-footer";

import { SkipSetupButton } from "@/features/organization/components/skip-setup-button";

/** Focused shell for organization setup: no app navigation, Skip always in reach. */
export default function OnboardingLayout({ children }: LayoutProps<"/onboarding">) {
  return (
    <div className="page-container flex min-h-dvh flex-col py-8">
      <header className="flex items-center justify-between gap-4">
        <Logo />
        <SkipSetupButton size="sm" />
      </header>
      <main className="mx-auto w-full max-w-settings flex-1 py-12">{children}</main>
      <AuthFooter />
    </div>
  );
}
