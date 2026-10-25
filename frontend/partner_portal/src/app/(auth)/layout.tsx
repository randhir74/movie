import { AuthLayout } from "@filmxfund/shared/features/auth/components/auth-layout";

import { portalContent } from "@/content/portal-content";

export default function PartnerAuthLayout({ children }: LayoutProps<"/">) {
  return <AuthLayout brandNote={portalContent.auth.brandNote}>{children}</AuthLayout>;
}
