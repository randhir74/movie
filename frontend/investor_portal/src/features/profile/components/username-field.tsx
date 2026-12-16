"use client";

import { Check, CircleCheck, CircleX, LoaderCircle } from "lucide-react";
import { useId, type ComponentProps } from "react";

import { FormField, getFieldInputProps } from "@filmxfund/shared/components/ui/form-field";
import { useDebouncedValue } from "@filmxfund/shared/lib/hooks/use-debounced-value";
import { cn } from "@filmxfund/shared/lib/utils";

import { USERNAME_CHECK_DELAY_MS, USERNAME_PREFIX } from "../constants";
import { profileContent } from "../content";
import { useUsernameAvailability } from "../hooks";
import { usernameSchema } from "../schemas";

const content = profileContent.aboutYou;

export interface UsernameFieldProps extends Omit<ComponentProps<"input">, "id" | "value"> {
  value: string;
  /** The username the user already has; never reported as taken. */
  currentUsername: string;
  error?: string;
}

/** Username input with an "@" prefix that checks availability as the user types. */
export function UsernameField({
  value,
  currentUsername,
  error,
  ...inputProps
}: UsernameFieldProps) {
  const inputId = useId();
  const parsed = usernameSchema.safeParse(value);
  const candidate = parsed.success && parsed.data !== currentUsername ? parsed.data : "";
  const debouncedCandidate = useDebouncedValue(candidate, USERNAME_CHECK_DELAY_MS);
  const availability = useUsernameAvailability(debouncedCandidate);

  const isWaiting =
    candidate !== "" && (candidate !== debouncedCandidate || availability.isFetching);
  const isAvailable =
    !error && !isWaiting && candidate !== "" && availability.data?.available === true;
  const status = error
    ? undefined
    : isWaiting
      ? {
          icon: LoaderCircle,
          text: content.usernameChecking,
          className: "text-fg-subtle",
          spin: true,
        }
      : candidate && availability.data?.available === true
        ? {
            icon: CircleCheck,
            text: content.usernameAvailable(candidate),
            className: "text-positive-fg",
          }
        : candidate && availability.data?.available === false
          ? { icon: CircleX, text: content.usernameTaken(candidate), className: "text-danger-fg" }
          : undefined;

  return (
    <FormField inputId={inputId} label={content.usernameLabel} error={error}>
      <div className="field-group">
        <span aria-hidden className="text-fg-subtle">
          {USERNAME_PREFIX}
        </span>
        <input
          className="field-group-input"
          autoComplete="username"
          autoCapitalize="none"
          spellCheck={false}
          value={value}
          {...getFieldInputProps(inputId, { hasHint: false, hasError: Boolean(error) })}
          {...inputProps}
        />
        {isAvailable && <Check aria-hidden className="size-4 shrink-0 text-positive-fg" />}
      </div>
      {status && (
        <p
          className={cn("flex items-center gap-2 type-body-s", status.className)}
          aria-live="polite"
        >
          <status.icon aria-hidden className={cn("size-4", status.spin && "animate-spin")} />
          {status.text}
        </p>
      )}
    </FormField>
  );
}
