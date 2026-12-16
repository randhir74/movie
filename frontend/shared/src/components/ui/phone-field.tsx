"use client";

import type { LucideIcon } from "lucide-react";
import { ChevronDown, CircleX } from "lucide-react";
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
  /** Countries in the picker before the number. */
  countries: readonly PhoneFieldCountry[];
  /** ISO code of the selected country. */
  countryCode: string;
  onCountryChange: (countryCode: string) => void;
  /** Accessible name of the country picker. */
  countryLabel: string;
  maxDigits: number;
  /** Digits per space-separated group in the displayed number. */
  digitGroupSize: number;
  clearButtonLabel: string;
  hint?: ReactNode;
  hintIcon?: LucideIcon;
  error?: string;
  labelAside?: ReactNode;
}

/** A country in the picker: shown as "🇮🇳 +91". */
export interface PhoneFieldCountry {
  code: string;
  name: string;
  dialCode: string;
  flag: string;
}

/** Mobile number input with a country code picker. Shows "98765 43210", reports digits only. */
export function PhoneField({
  label,
  value,
  onValueChange,
  countries,
  countryCode,
  onCountryChange,
  countryLabel,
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
        <div className="relative flex shrink-0 items-center border-r border-line pr-2">
          <select
            aria-label={countryLabel}
            value={countryCode}
            onChange={(event) => onCountryChange(event.target.value)}
            className="field-group-select"
          >
            {countries.map((country) => (
              <option key={country.code} value={country.code} aria-label={country.name}>
                {country.flag} {country.dialCode}
              </option>
            ))}
          </select>
          <ChevronDown aria-hidden className="pointer-events-none -ml-5 size-4 text-fg-subtle" />
        </div>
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
