import { AppRoot, rootMetadata } from "@filmxfund/shared/components/layout/app-root";

import { siteContent } from "@/content/site-content";

import "./globals.css";

export const metadata = rootMetadata(siteContent.metadata);

export default function RootLayout({ children }: LayoutProps<"/">) {
  return <AppRoot>{children}</AppRoot>;
}
