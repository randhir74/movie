"use client";

import { X } from "lucide-react";
import { useId, useState, type KeyboardEvent } from "react";

import { cn } from "@filmxfund/shared/lib/utils";

export interface TagsInputProps {
  /** The current tags (already normalized). */
  value: string[];
  /** Called with the next tag list whenever one is added or removed. */
  onChange: (next: string[]) => void;
  /** Normalizes one raw entry; return "" to reject it. Keeps this primitive generic. */
  normalize: (raw: string) => string;
  /** Most tags allowed; adding stops once reached. */
  max: number;
  label: string;
  hint?: string;
  placeholder?: string;
  /** Builds the remove button's accessible label for a tag. */
  removeLabel: (tag: string) => string;
  disabled?: boolean;
}

/**
 * A free-text chip input: type a value and confirm with Enter or comma to add it
 * as a removable chip; Backspace on an empty field removes the last chip. Pasting
 * comma-separated text adds each piece. Entries are normalized and de-duplicated,
 * and adding stops at `max`. Generic — the caller supplies `normalize`.
 */
export function TagsInput({
  value,
  onChange,
  normalize,
  max,
  label,
  hint,
  placeholder,
  removeLabel,
  disabled,
}: TagsInputProps) {
  const [draft, setDraft] = useState("");
  const inputId = useId();
  const atMax = value.length >= max;

  function addFrom(raw: string) {
    const next = [...value];
    for (const piece of raw.split(",")) {
      if (next.length >= max) break;
      const tag = normalize(piece);
      if (tag !== "" && !next.includes(tag)) next.push(tag);
    }
    if (next.length !== value.length) onChange(next);
  }

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    if (event.key === "Enter" || event.key === ",") {
      event.preventDefault();
      addFrom(draft);
      setDraft("");
    } else if (event.key === "Backspace" && draft === "" && value.length > 0) {
      onChange(value.slice(0, -1));
    }
  }

  function removeTag(tag: string) {
    onChange(value.filter((other) => other !== tag));
  }

  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={inputId} className="type-overline text-fg-muted">
        {label}
      </label>
      {hint && <p className="type-label-s text-fg-subtle">{hint}</p>}
      <div
        className={cn(
          "flex min-h-12 flex-wrap items-center gap-1.5 rounded-md border border-line bg-surface px-2 py-1.5 transition-colors focus-within:border-gold",
          disabled && "bg-sunken",
        )}
      >
        {value.map((tag) => (
          <span
            key={tag}
            className="flex items-center gap-1 rounded-full border border-gold bg-tint-gold py-0.5 pr-1 pl-2.5 type-label-s text-fg"
          >
            {tag}
            <button
              type="button"
              onClick={() => removeTag(tag)}
              aria-label={removeLabel(tag)}
              disabled={disabled}
              className="grid size-4 place-items-center rounded-full text-fg-muted hover:text-fg"
            >
              <X aria-hidden className="size-3" />
            </button>
          </span>
        ))}
        <input
          id={inputId}
          type="text"
          value={draft}
          disabled={disabled || atMax}
          placeholder={atMax ? "" : placeholder}
          onChange={(event) => {
            if (event.target.value.includes(",")) {
              addFrom(event.target.value);
              setDraft("");
            } else {
              setDraft(event.target.value);
            }
          }}
          onKeyDown={handleKeyDown}
          onBlur={() => {
            if (draft.trim() !== "") {
              addFrom(draft);
              setDraft("");
            }
          }}
          className="h-8 min-w-24 flex-1 bg-transparent px-1 type-body-s text-fg outline-none placeholder:text-fg-subtle disabled:cursor-not-allowed"
        />
      </div>
    </div>
  );
}
