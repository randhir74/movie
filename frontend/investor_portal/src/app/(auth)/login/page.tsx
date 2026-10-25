import type { Metadata } from "next";

import { LoginFlow } from "@filmxfund/shared/features/auth/components/login-flow";
import { authContent } from "@filmxfund/shared/features/auth/content";

import { investorRoutes, LOGIN_CONTACT_TYPE, PORTAL } from "@/config/portal";
import { portalContent } from "@/content/portal-content";

export const metadata: Metadata = { title: authContent.loginTitle };

export default function LoginPage() {
  return (
    <LoginFlow
      portal={PORTAL}
      contactType={LOGIN_CONTACT_TYPE}
      newUserNotice={portalContent.auth.newUserNotice}
      newUserPath={investorRoutes.signup}
    />
  );
}
