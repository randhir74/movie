import type { Metadata } from "next";

import { LoginFlow } from "@filmxfund/shared/features/auth/components/login-flow";
import { authContent } from "@filmxfund/shared/features/auth/content";

import { LOGIN_CONTACT_TYPE, partnerRoutes, PORTAL } from "@/config/portal";
import { portalContent } from "@/content/portal-content";

export const metadata: Metadata = { title: authContent.loginTitle };

// Partner signup asks for nothing beyond the verified email (AUTH-019). New
// partners are then offered organization setup, which they can skip (ORG-015).
export default function LoginPage() {
  return (
    <LoginFlow
      portal={PORTAL}
      contactType={LOGIN_CONTACT_TYPE}
      newUserNotice={portalContent.auth.newUserNotice}
      newUserPath={partnerRoutes.organizationSetup}
    />
  );
}
