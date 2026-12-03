"use client";

import { X } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";

import { TextField } from "@filmxfund/shared/components/ui/text-field";

import { profileContent } from "../content";

const content = profileContent.work;

export interface WorkLinkFieldsProps {
  heading: string;
  urlProps: ComponentProps<"input">;
  urlError?: string;
  titleProps: ComponentProps<"input">;
  titleError?: string;
  onRemove?: () => void;
  /** Actions under the fields, e.g. Save in edit profile. */
  actions?: ReactNode;
}

/** One work link card: video link, optional title and an optional remove button. */
export function WorkLinkFields({
  heading,
  urlProps,
  urlError,
  titleProps,
  titleError,
  onRemove,
  actions,
}: WorkLinkFieldsProps) {
  return (
    <div className="card flex flex-col gap-4 p-4">
      <div className="flex items-center justify-between gap-4">
        <span className="flex items-center gap-2 type-label text-fg">
          <span aria-hidden className="size-1.5 rounded-full bg-gold" />
          {heading}
        </span>
        {onRemove && (
          <button
            type="button"
            onClick={onRemove}
            aria-label={content.removeWorkLink}
            className="text-fg-subtle transition-colors hover:text-fg"
          >
            <X aria-hidden className="size-5" />
          </button>
        )}
      </div>
      <TextField
        label={content.videoLinkLabel}
        type="url"
        inputMode="url"
        autoCapitalize="none"
        placeholder={content.videoLinkPlaceholder}
        error={urlError}
        {...urlProps}
      />
      <TextField
        label={content.titleLabel}
        placeholder={content.titlePlaceholder}
        error={titleError}
        {...titleProps}
      />
      {actions}
    </div>
  );
}
