"use client";

import { X } from "lucide-react";
import { useId, type ComponentProps } from "react";

import { TextField } from "@filmxfund/shared/components/ui/text-field";

import { SOCIAL_PLATFORMS } from "../constants";
import { profileContent } from "../content";

const content = profileContent.work;

export interface SocialProfileFieldsProps {
  platformProps: ComponentProps<"select">;
  urlProps: ComponentProps<"input">;
  urlError?: string;
  onRemove?: () => void;
}

/** One social profile row: platform picker, link and an optional remove button. */
export function SocialProfileFields({
  platformProps,
  urlProps,
  urlError,
  onRemove,
}: SocialProfileFieldsProps) {
  const platformId = useId();
  return (
    <div className="flex items-start gap-2">
      <label htmlFor={platformId} className="sr-only">
        {content.platformLabel}
      </label>
      <select
        id={platformId}
        className="field w-32 shrink-0 cursor-pointer px-3"
        {...platformProps}
      >
        {SOCIAL_PLATFORMS.map((platform) => (
          <option key={platform.value} value={platform.value}>
            {platform.label}
          </option>
        ))}
      </select>
      <TextField
        label={<span className="sr-only">{content.profileLinkLabel}</span>}
        className="min-w-0 flex-1 gap-0"
        type="url"
        inputMode="url"
        autoCapitalize="none"
        placeholder={content.profileLinkPlaceholder}
        error={urlError}
        {...urlProps}
      />
      {onRemove && (
        <button
          type="button"
          onClick={onRemove}
          aria-label={content.removeProfile}
          className="grid h-12 w-10 shrink-0 place-items-center text-fg-subtle transition-colors hover:text-fg"
        >
          <X aria-hidden className="size-5" />
        </button>
      )}
    </div>
  );
}
