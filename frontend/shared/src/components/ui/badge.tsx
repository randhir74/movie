import type { LucideIcon } from "lucide-react";
import type { ComponentProps } from "react";

import { cn } from "@filmxfund/shared/lib/utils";

const toneClassNames = {
  neutral: "badge-neutral",
  gold: "badge-gold",
  positive: "badge-positive",
  danger: "badge-danger",
  info: "badge-info",
  outline: "badge-outline",
} as const;

export type BadgeTone = keyof typeof toneClassNames;

export interface BadgeProps extends ComponentProps<"span"> {
  tone?: BadgeTone;
  icon?: LucideIcon;
}

/** Small status pill. Tones carry meaning (positive = done/verified, danger = needs action). */
export function Badge({
  tone = "neutral",
  icon: Icon,
  className,
  children,
  ...spanProps
}: BadgeProps) {
  return (
    <span className={cn("badge", toneClassNames[tone], className)} {...spanProps}>
      {Icon && <Icon aria-hidden />}
      {children}
    </span>
  );
}
