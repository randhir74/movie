"use client";

import { useRef, type ClipboardEvent, type KeyboardEvent } from "react";

/** Placeholder for an empty box, so later digits keep their position. */
const EMPTY_SLOT = " ";

export interface OtpInputProps {
  length: number;
  /**
   * Entered code, one character per box; empty boxes are spaces ("48 916").
   * A complete code is exactly `length` digits.
   */
  value: string;
  onChange: (value: string) => void;
  /** Accessible name for each box, e.g. (1, 6) => "Digit 1 of 6". */
  getDigitLabel: (position: number, length: number) => string;
  isInvalid?: boolean;
  isDisabled?: boolean;
  shouldAutoFocus?: boolean;
  /** Id of the element describing the input (hint or error). */
  describedBy?: string;
}

/**
 * One-time code entry as separate digit boxes. Supports typing, backspace,
 * arrow keys, pasting the whole code and SMS autofill (on the first box).
 */
export function OtpInput({
  length,
  value,
  onChange,
  getDigitLabel,
  isInvalid = false,
  isDisabled = false,
  shouldAutoFocus = false,
  describedBy,
}: OtpInputProps) {
  const inputRefs = useRef<(HTMLInputElement | null)[]>([]);
  const digits = Array.from({ length }, (_, index) => (value[index] ?? EMPTY_SLOT).trim());

  const emitDigits = (nextDigits: string[]) =>
    onChange(
      nextDigits
        .map((digit) => digit || EMPTY_SLOT)
        .join("")
        .trimEnd(),
    );

  const focusBox = (index: number) => {
    const boundedIndex = Math.min(Math.max(index, 0), length - 1);
    inputRefs.current[boundedIndex]?.focus();
    inputRefs.current[boundedIndex]?.select();
  };

  const writeDigits = (startIndex: number, incoming: string) => {
    const incomingDigits = incoming.replace(/\D/g, "");
    if (!incomingDigits) return;
    const nextDigits = [...digits];
    incomingDigits
      .slice(0, length - startIndex)
      .split("")
      .forEach((digit, offset) => {
        nextDigits[startIndex + offset] = digit;
      });
    emitDigits(nextDigits);
    focusBox(startIndex + incomingDigits.length);
  };

  const handleKeyDown = (index: number, event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key === "Backspace" && !digits[index] && index > 0) {
      // Empty box: Backspace clears the previous box and moves back to it.
      event.preventDefault();
      const nextDigits = [...digits];
      nextDigits[index - 1] = "";
      emitDigits(nextDigits);
      focusBox(index - 1);
    } else if (event.key === "ArrowLeft") {
      event.preventDefault();
      focusBox(index - 1);
    } else if (event.key === "ArrowRight") {
      event.preventDefault();
      focusBox(index + 1);
    }
  };

  const handleChange = (index: number, inputValue: string) => {
    if (inputValue === "") {
      const nextDigits = [...digits];
      nextDigits[index] = "";
      emitDigits(nextDigits);
      return;
    }
    // Usually one digit; the whole code when the OS autofills it from SMS.
    writeDigits(index, inputValue);
  };

  const handlePaste = (index: number, event: ClipboardEvent<HTMLInputElement>) => {
    event.preventDefault();
    writeDigits(index, event.clipboardData.getData("text"));
  };

  return (
    <div className="flex justify-between gap-2" role="group" aria-describedby={describedBy}>
      {digits.map((digit, index) => (
        <input
          key={index}
          ref={(element) => {
            inputRefs.current[index] = element;
          }}
          type="text"
          inputMode="numeric"
          autoComplete={index === 0 ? "one-time-code" : "off"}
          pattern="[0-9]*"
          maxLength={index === 0 ? length : 1}
          value={digit}
          aria-label={getDigitLabel(index + 1, length)}
          aria-invalid={isInvalid || undefined}
          data-filled={digit !== "" || undefined}
          disabled={isDisabled}
          autoFocus={shouldAutoFocus && index === 0}
          className="otp-digit"
          onChange={(event) => handleChange(index, event.target.value)}
          onKeyDown={(event) => handleKeyDown(index, event)}
          onPaste={(event) => handlePaste(index, event)}
          onFocus={(event) => event.target.select()}
        />
      ))}
    </div>
  );
}
