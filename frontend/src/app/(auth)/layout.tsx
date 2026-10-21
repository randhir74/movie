import { AuthBrandPanel } from "@/features/auth/components/auth-brand-panel";
import { AuthFooter } from "@/features/auth/components/auth-footer";
import { AuthTopBar } from "@/features/auth/components/auth-top-bar";

/** Split layout for login and signup: brand panel (desktop) + form column. */
export default function AuthLayout({ children }: LayoutProps<"/">) {
  return (
    <div className="flex min-h-dvh flex-1">
      <AuthBrandPanel className="hidden lg:flex lg:w-5/12" />
      <div className="page-container flex flex-1 flex-col py-8">
        <AuthTopBar />
        <main className="flex flex-1 items-center justify-center py-12">
          <div className="w-full max-w-form">{children}</div>
        </main>
        <AuthFooter />
      </div>
    </div>
  );
}
