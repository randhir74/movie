"use client";

import type { LucideIcon } from "lucide-react";
import { CircleX } from "lucide-react";
import { useId, useRef, type ComponentProps, type ReactNode } from "react";

import { groupDigits } from "@filmxfund/shared/lib/format";

import { FormField, getFieldInputProps } from "./form-field";

export interface PhoneFieldProps extends Omit<
  ComponentProps<"input">,
  "id" | "value" | "onChange" | "type" | "maxLength"
> {
  label: ReactNode;
  /** National number digits only, e.g. "9876543210". */
  value: string;
  onValueChange: (digits: string) => void;
  /** Shown before the input, e.g. "+91". */
  dialingCode: string;
  /** Emoji flag shown next to the dialing code. */
  countryFlag?: string;
  maxDigits: number;
  /** Digits per space-separated group in the displayed number. */
  digitGroupSize: number;
  clearButtonLabel: string;
  hint?: ReactNode;
  hintIcon?: LucideIcon;
  error?: string;
  labelAside?: ReactNode;
}

/** Mobile number input with a fixed country code. Shows "98765 43210", reports digits only. */
export function PhoneField({
  label,
  value,
  onValueChange,
  dialingCode,
  countryFlag,
  maxDigits,
  digitGroupSize,
  clearButtonLabel,
  hint,
  hintIcon,
  error,
  labelAside,
  ...inputProps
}: PhoneFieldProps) {
  const inputId = useId();
  const inputRef = useRef<HTMLInputElement>(null);

  const handleClear = () => {
    onValueChange("");
    inputRef.current?.focus();
  };

  return (
    <FormField
      inputId={inputId}
      label={label}
      hint={hint}
      hintIcon={hintIcon}
      error={error}
      labelAside={labelAside}
    >
      <div className="field-group">
        <span className="flex shrink-0 items-center gap-2 border-r border-line pr-3">
          {countryFlag && <span aria-hidden>{countryFlag}</span>}
          {dialingCode}
        </span>
        <input
          ref={inputRef}
          type="tel"
          inputMode="numeric"
          autoComplete="tel-national"
          className="field-group-input tabular-nums"
          value={groupDigits(value, digitGroupSize)}
          onChange={(event) =>
            onValueChange(event.target.value.replace(/\D/g, "").slice(0, maxDigits))
          }
          {...getFieldInputProps(inputId, { hasHint: Boolean(hint), hasError: Boolean(error) })}
          {...inputProps}
        />
        {value && (
          <button
            type="button"
            onClick={handleClear}
            aria-label={clearButtonLabel}
            className="shrink-0 text-fg-subtle transition-colors hover:text-fg"
          >
            <CircleX aria-hidden className="size-5" />
          </button>
        )}
      </div>
    </FormField>
  );
}
