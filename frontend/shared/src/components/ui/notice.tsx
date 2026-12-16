import type { LucideIcon } from "lucide-react";
import type { ComponentProps } from "react";

import { cn } from "@filmxfund/shared/lib/utils";

const toneClassNames = {
  neutral: "notice-neutral",
  danger: "notice-danger",
  positive: "notice-positive",
  info: "notice-info",
} as const;

export interface NoticeProps extends ComponentProps<"div"> {
  tone?: keyof typeof toneClassNames;
  icon: LucideIcon;
}

/** Inline message box. Pass role="alert" for errors that appear after an action. */
export function Notice({
  tone = "neutral",
  icon: Icon,
  className,
  children,
  ...divProps
}: NoticeProps) {
  return (
    <div className={cn("notice", toneClassNames[tone], className)} {...divProps}>
      <Icon aria-hidden />
      <div>{children}</div>
    </div>
  );
}
