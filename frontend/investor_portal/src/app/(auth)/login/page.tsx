import type { Metadata } from "next";

import { LoginFlow } from "@filmxfund/shared/features/auth/components/login-flow";
import { authContent } from "@filmxfund/shared/features/auth/content";

import { investorRoutes, PORTAL } from "@/config/portal";
import { portalContent } from "@/content/portal-content";

export const metadata: Metadata = { title: authContent.phoneStep.title };

export default function LoginPage() {
  return (
    <LoginFlow
      portal={PORTAL}
      newUserNotice={portalContent.auth.newUserNotice}
      newUserPath={investorRoutes.signup}
    />
  );
}
