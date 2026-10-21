import { Check, type LucideIcon } from "lucide-react";
import type { ComponentProps } from "react";

import { cn } from "@/lib/utils";

export interface ChoiceCardProps extends Omit<ComponentProps<"input">, "type"> {
  icon: LucideIcon;
  title: string;
  description: string;
}

/** Selectable option card with checkbox semantics (one of several may be chosen). */
export function ChoiceCard({
  icon: Icon,
  title,
  description,
  className,
  ...inputProps
}: ChoiceCardProps) {
  return (
    <label className={cn("choice-card", className)}>
      <span className="choice-card-icon">
        <Icon aria-hidden className="size-5" />
      </span>
      <span className="flex flex-1 flex-col gap-1">
        <span className="type-h4 text-fg">{title}</span>
        <span className="type-body-s text-fg-muted">{description}</span>
      </span>
      <span className="checkbox">
        <input type="checkbox" className="checkbox-input peer" {...inputProps} />
        <Check aria-hidden strokeWidth={3} className="checkbox-mark" />
      </span>
    </label>
  );
}
