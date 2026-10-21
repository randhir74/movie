import type { Metadata } from "next";

import { authContent } from "@/features/auth/content";
import { LoginFlow } from "@/features/auth/components/login-flow";

export const metadata: Metadata = { title: authContent.phoneStep.title };

export default function LoginPage() {
  return <LoginFlow />;
}
