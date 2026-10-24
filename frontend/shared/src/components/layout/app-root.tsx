import type { Metadata } from "next";
import { DM_Serif_Display, Inter } from "next/font/google";
import type { ReactNode } from "react";

import { siteConfig } from "@filmxfund/shared/config/site";
import { cn } from "@filmxfund/shared/lib/utils";
import { QueryProvider } from "@filmxfund/shared/providers/query-provider";

const inter = Inter({
  variable: "--font-inter",
  subsets: ["latin"],
});

const dmSerif = DM_Serif_Display({
  variable: "--font-dm-serif",
  subsets: ["latin"],
  weight: "400",
  style: ["normal", "italic"],
});

export interface RootMetadataOptions {
  /** The app's name in browser tabs, e.g. "FilmXFund for Filmmakers". */
  title: string;
  description: string;
}

/** Root metadata for a portal app. Page titles render as "Page · {title}". */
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

/** <html> and <body> for every portal app: fonts, language and providers. */
export function AppRoot({ children }: AppRootProps) {
  return (
    <html lang="en-IN" className={cn(inter.variable, dmSerif.variable, "h-full")}>
      <body className="flex min-h-full flex-col">
        <QueryProvider>{children}</QueryProvider>
      </body>
    </html>
  );
}
