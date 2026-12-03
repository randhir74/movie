import Link from "next/link";

import { routes } from "@filmxfund/shared/config/routes";
import { siteConfig } from "@filmxfund/shared/config/site";
import { cn } from "@filmxfund/shared/lib/utils";

export interface LogoProps {
  /** "header" is the larger italic mark of the signed-in app header. */
  variant?: "default" | "header";
  className?: string;
}

/** The wordmark in the display serif. Links home. */
export function Logo({ variant = "default", className }: LogoProps) {
  return (
    <Link
      href={routes.home}
      aria-label={siteConfig.name}
      className={cn(
        variant === "header" ? "type-wordmark-header" : "type-wordmark",
        "text-fg",
        className,
      )}
    >
      {siteConfig.name}
    </Link>
  );
}
