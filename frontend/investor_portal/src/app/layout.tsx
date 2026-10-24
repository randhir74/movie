import { AppRoot, rootMetadata } from "@filmxfund/shared/components/layout/app-root";

import { portalContent } from "@/content/portal-content";

import "./globals.css";

export const metadata = rootMetadata(portalContent.metadata);

export default function RootLayout({ children }: LayoutProps<"/">) {
  return <AppRoot>{children}</AppRoot>;
}
