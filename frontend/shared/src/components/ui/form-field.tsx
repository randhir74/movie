import type { LucideIcon } from "lucide-react";
import { CircleAlert } from "lucide-react";
import type { ReactNode } from "react";

import { cn } from "@filmxfund/shared/lib/utils";

/** Ids that tie an input to its hint/error text for screen readers. */
export function getFieldDescriptionIds(inputId: string) {
  return { hintId: `${inputId}-hint`, errorId: `${inputId}-error` };
}

/** Accessibility props for an input rendered inside a FormField. */
export function getFieldInputProps(
  inputId: string,
  { hasHint, hasError }: { hasHint: boolean; hasError: boolean },
) {
  const { hintId, errorId } = getFieldDescriptionIds(inputId);
  const describedBy = hasError ? errorId : hasHint ? hintId : undefined;
  return { id: inputId, "aria-invalid": hasError || undefined, "aria-describedby": describedBy };
}

export interface FormFieldProps {
  inputId: string;
  label: ReactNode;
  /** Shown under the input when there is no error. */
  hint?: ReactNode;
  hintIcon?: LucideIcon;
  error?: string;
  /** Small text on the right of the label row, e.g. a character counter. */
  labelAside?: ReactNode;
  className?: string;
  children: ReactNode;
}

/** Label + input slot + hint or error. Use getFieldInputProps() on the input. */
export function FormField({
  inputId,
  label,
  hint,
  hintIcon: HintIcon,
  error,
  labelAside,
  className,
  children,
}: FormFieldProps) {
  const { hintId, errorId } = getFieldDescriptionIds(inputId);

  return (
    <div className={cn("flex flex-col gap-2", className)}>
      <div className="flex items-baseline justify-between gap-4">
        <label htmlFor={inputId} className="field-label">
          {label}
        </label>
        {labelAside}
      </div>
      {children}
      {error ? (
        <p id={errorId} className="field-error" role="alert">
          <CircleAlert aria-hidden />
          {error}
        </p>
      ) : (
        hint && (
          <p id={hintId} className="field-hint">
            {HintIcon && <HintIcon aria-hidden />}
            {hint}
          </p>
        )
      )}
    </div>
  );
}
