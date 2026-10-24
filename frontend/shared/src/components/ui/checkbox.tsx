import { Check } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";

import { cn } from "@filmxfund/shared/lib/utils";

export interface CheckboxProps extends Omit<ComponentProps<"input">, "type"> {
  label: ReactNode;
}

/** Checkbox with a text label. Links inside the label stay clickable. */
export function Checkbox({ label, className, ...inputProps }: CheckboxProps) {
  return (
    <label
      className={cn("flex cursor-pointer items-start gap-3 type-body-s text-fg-muted", className)}
    >
      <span className="checkbox mt-px">
        <input type="checkbox" className="checkbox-input peer" {...inputProps} />
        <Check aria-hidden strokeWidth={3} className="checkbox-mark" />
      </span>
      <span>{label}</span>
    </label>
  );
}
