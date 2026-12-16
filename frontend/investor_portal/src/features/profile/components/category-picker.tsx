"use client";

import { Check, CircleAlert } from "lucide-react";
import { useId } from "react";

import { Badge } from "@filmxfund/shared/components/ui/badge";

import { MAX_CATEGORIES } from "../constants";
import { profileContent } from "../content";
import type { Category } from "../types";

const content = profileContent.craft;

export interface CategoryPickerProps {
  categories: Category[];
  /** Selected category slugs. */
  selected: string[];
  onChange: (selected: string[]) => void;
  error?: string;
}

/** Toggleable category chips; once the maximum is chosen, the rest are dimmed. */
export function CategoryPicker({ categories, selected, onChange, error }: CategoryPickerProps) {
  const labelId = useId();
  const isFull = selected.length >= MAX_CATEGORIES;

  const toggle = (slug: string) =>
    onChange(
      selected.includes(slug) ? selected.filter((chosen) => chosen !== slug) : [...selected, slug],
    );

  return (
    <div role="group" aria-labelledby={labelId} className="flex flex-col gap-3">
      <div className="flex items-center justify-between gap-4">
        <span id={labelId} className="field-label">
          {content.label}
        </span>
        <Badge tone={isFull ? "gold" : "outline"} aria-live="polite">
          {content.selectedCount(selected.length)}
        </Badge>
      </div>
      <div className="flex flex-wrap gap-2">
        {categories.map((category) => {
          const isSelected = selected.includes(category.slug);
          return (
            <button
              key={category.slug}
              type="button"
              className="chip"
              aria-pressed={isSelected}
              disabled={!isSelected && isFull}
              onClick={() => toggle(category.slug)}
            >
              {isSelected && <Check aria-hidden className="text-gold" />}
              {category.name}
            </button>
          );
        })}
      </div>
      {error ? (
        <p className="field-error" role="alert">
          <CircleAlert aria-hidden />
          {error}
        </p>
      ) : (
        isFull && <p className="field-hint">{content.fullHint}</p>
      )}
    </div>
  );
}
