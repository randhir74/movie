import type { Metadata } from "next";
import { Suspense } from "react";

import { authContent } from "@/features/auth/content";
import { SignupGate } from "@/features/auth/components/signup-gate";

export const metadata: Metadata = { title: authContent.signup.title };

export default function SignupPage() {
  return (
    <Suspense>
      <SignupGate />
    </Suspense>
  );
}
