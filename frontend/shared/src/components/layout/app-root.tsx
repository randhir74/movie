import type { Metadata } from "next";
import { Inter, Newsreader } from "next/font/google";
import type { ReactNode } from "react";

import { siteConfig } from "@filmxfund/shared/config/site";
import { cn } from "@filmxfund/shared/lib/utils";
import { QueryProvider } from "@filmxfund/shared/providers/query-provider";

const inter = Inter({
  variable: "--font-inter",
  subsets: ["latin"],
});

const newsreader = Newsreader({
  variable: "--font-newsreader",
  subsets: ["latin"],
  weight: ["400", "500"],
});

export interface RootMetadataOptions {
  /** The app's name in browser tabs. */
  title: string;
  description: string;
}

/** Root metadata for the app. Page titles render as "Page · {title}". */
export function rootMetadata({ title, description }: RootMetadataOptions): Metadata {
  return {
    metadataBase: new URL(siteConfig.url),
    title: { default: title, template: `%s · ${title}` },
    description,
  };
}

export interface AppRootProps {
  children: ReactNode;
}

/** <html> and <body> for the app: fonts, language and providers. */
export function AppRoot({ children }: AppRootProps) {
  return (
    <html lang="en-IN" className={cn(inter.variable, newsreader.variable, "h-full")}>
      <body className="flex min-h-full flex-col">
        <QueryProvider>{children}</QueryProvider>
      </body>
    </html>
  );
}
