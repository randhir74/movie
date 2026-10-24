"use client";

import { useId, type ComponentProps, type ReactNode } from "react";

import { cn } from "@filmxfund/shared/lib/utils";

import { FormField, getFieldInputProps } from "./form-field";

export interface TextFieldProps extends Omit<ComponentProps<"input">, "id"> {
  label: ReactNode;
  hint?: ReactNode;
  error?: string;
  /** Small text on the right of the label row, e.g. "Optional". */
  labelAside?: ReactNode;
  /** Wrapper class; use `inputClassName` to style the input itself. */
  className?: string;
  inputClassName?: string;
}

/** Labelled text input with hint and error. Works with react-hook-form's register(). */
export function TextField({
  label,
  hint,
  error,
  labelAside,
  className,
  inputClassName,
  ...inputProps
}: TextFieldProps) {
  const inputId = useId();

  return (
    <FormField
      inputId={inputId}
      label={label}
      hint={hint}
      error={error}
      labelAside={labelAside}
      className={className}
    >
      <input
        className={cn("field", inputClassName)}
        {...getFieldInputProps(inputId, { hasHint: Boolean(hint), hasError: Boolean(error) })}
        {...inputProps}
      />
    </FormField>
  );
}
