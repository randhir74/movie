import type { Metadata } from "next";

import { LoginFlow } from "@filmxfund/shared/features/auth/components/login-flow";
import { authContent } from "@filmxfund/shared/features/auth/content";

import { PORTAL } from "@/config/portal";
import { portalContent } from "@/content/portal-content";

export const metadata: Metadata = { title: authContent.phoneStep.title };

// Partner signup asks for nothing beyond the verified contact (AUTH-019), so new
// partners go straight to the dashboard.
export default function LoginPage() {
  return <LoginFlow portal={PORTAL} newUserNotice={portalContent.auth.newUserNotice} />;
}
