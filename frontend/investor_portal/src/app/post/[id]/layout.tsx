import type { ReactNode } from "react";

import { AppHeader } from "@/features/profile/components/app-header";

export default function PostLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <AppHeader />
      <main className="page-container flex flex-1 flex-col py-8">
        <div className="mx-auto w-full max-w-reading">{children}</div>
      </main>
    </>
  );
}
