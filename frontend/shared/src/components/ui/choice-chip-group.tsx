"use client";

import { CircleAlert } from "lucide-react";
import { useId, type ReactNode } from "react";

import { cn } from "@filmxfund/shared/lib/utils";

import { getFieldDescriptionIds } from "./form-field";

export interface ChoiceChipOption<Value extends string> {
  value: Value;
  label: string;
}

export interface ChoiceChipGroupProps<Value extends string> {
  legend: ReactNode;
  name: string;
  options: readonly ChoiceChipOption<Value>[];
  /** Empty string when nothing is selected. */
  value: Value | "";
  onValueChange: (value: Value) => void;
  hint?: ReactNode;
  error?: string;
  className?: string;
}

/** Single choice from a few options, shown as tiles (radio inputs under the hood). */
export function ChoiceChipGroup<Value extends string>({
  legend,
  name,
  options,
  value,
  onValueChange,
  hint,
  error,
  className,
}: ChoiceChipGroupProps<Value>) {
  const groupId = useId();
  const { hintId, errorId } = getFieldDescriptionIds(groupId);
  const describedBy = error ? errorId : hint ? hintId : undefined;

  return (
    <fieldset
      className={cn("flex flex-col gap-2", className)}
      aria-describedby={describedBy}
      data-invalid={error ? true : undefined}
    >
      {/* Must stay the fieldset's first child to name the group. */}
      <legend className="field-label">{legend}</legend>
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
        {options.map((option) => (
          <label key={option.value} className="chip">
            <input
              type="radio"
              className="sr-only"
              name={name}
              value={option.value}
              checked={value === option.value}
              onChange={() => onValueChange(option.value)}
            />
            <span aria-hidden className="chip-dot" />
            {option.label}
          </label>
        ))}
      </div>
      {error ? (
        <p id={errorId} className="field-error" role="alert">
          <CircleAlert aria-hidden />
          {error}
        </p>
      ) : (
        hint && (
          <p id={hintId} className="field-hint">
            {hint}
          </p>
        )
      )}
    </fieldset>
  );
}
