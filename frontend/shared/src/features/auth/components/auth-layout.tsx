import type { ReactNode } from "react";

export interface AuthLayoutProps {
  children: ReactNode;
}

/** Single centred column for login and profile setup, on every screen size. */
export function AuthLayout({ children }: AuthLayoutProps) {
  return (
    <main className="page-container flex min-h-dvh flex-col py-6">
      <div className="mx-auto flex w-full max-w-form flex-1 flex-col">{children}</div>
    </main>
  );
}
