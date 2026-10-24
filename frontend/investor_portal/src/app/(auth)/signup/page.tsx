import type { Metadata } from "next";
import { Suspense } from "react";

import { SignupGate } from "@/features/signup/components/signup-gate";
import { signupContent } from "@/features/signup/content";

export const metadata: Metadata = { title: signupContent.title };

export default function SignupPage() {
  return (
    <Suspense>
      <SignupGate />
    </Suspense>
  );
}
