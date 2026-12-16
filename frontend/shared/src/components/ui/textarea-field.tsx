"use client";

import { useId, type ComponentProps, type ReactNode } from "react";

import { cn } from "@filmxfund/shared/lib/utils";

import { FormField, getFieldInputProps } from "./form-field";

export interface TextareaFieldProps extends Omit<ComponentProps<"textarea">, "id"> {
  label: ReactNode;
  hint?: ReactNode;
  error?: string;
  /** Small text on the right of the label row, e.g. a character counter. */
  labelAside?: ReactNode;
  className?: string;
  textareaClassName?: string;
}

/** Labelled multi-line input with hint and error. Works with react-hook-form's register(). */
export function TextareaField({
  label,
  hint,
  error,
  labelAside,
  className,
  textareaClassName,
  ...textareaProps
}: TextareaFieldProps) {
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
      <textarea
        className={cn("field field-multiline", textareaClassName)}
        {...getFieldInputProps(inputId, { hasHint: Boolean(hint), hasError: Boolean(error) })}
        {...textareaProps}
      />
    </FormField>
  );
}
