import Link from "next/link";

import { routes } from "@filmxfund/shared/config/routes";
import { siteConfig } from "@filmxfund/shared/config/site";
import { cn } from "@filmxfund/shared/lib/utils";

export interface LogoProps {
  className?: string;
}

/** FilmXFund wordmark — the "X" is set in gold italic. Links home. */
export function Logo({ className }: LogoProps) {
  return (
    <Link
      href={routes.home}
      aria-label={siteConfig.name}
      className={cn("type-wordmark text-fg", className)}
    >
      Film<span className="text-gold italic">X</span>Fund
    </Link>
  );
}
