import type { Metadata } from "next";
import { Suspense } from "react";

import { EditProfileGate } from "@/features/profile/components/edit-profile-gate";
import { profileContent } from "@/features/profile/content";

export const metadata: Metadata = { title: profileContent.edit.title };

export default function EditProfilePage() {
  return (
    <Suspense fallback={<div className="flex-1" aria-busy="true" />}>
      <EditProfileGate />
    </Suspense>
  );
}
