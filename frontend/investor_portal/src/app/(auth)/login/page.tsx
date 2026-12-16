import type { Metadata } from "next";

import { routes } from "@filmxfund/shared/config/routes";
import { LoginFlow } from "@filmxfund/shared/features/auth/components/login-flow";
import { authContent } from "@filmxfund/shared/features/auth/content";

import { LOGIN_CONTACT_TYPE } from "@/config/app";

export const metadata: Metadata = { title: authContent.loginTitle };

export default function LoginPage() {
  return <LoginFlow contactType={LOGIN_CONTACT_TYPE} newUserPath={routes.setup} />;
}
