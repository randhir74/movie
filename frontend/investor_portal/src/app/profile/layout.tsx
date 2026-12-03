import { AppHeader } from "@/features/profile/components/app-header";

/** Signed-in pages: one centred column, like the login and setup screens. */
export default function ProfileLayout({ children }: LayoutProps<"/profile">) {
  return (
    <>
      <AppHeader />
      <main className="page-container flex flex-1 flex-col py-8">
        <div className="mx-auto w-full max-w-form">{children}</div>
      </main>
    </>
  );
}
