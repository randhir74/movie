import type { ReactNode } from "react";

export interface SectionHeaderProps {
  /** Step number shown in a gold ring, e.g. 1 for "Step 1 of 3". */
  number?: number;
  title: string;
  /** Small tag on the right, e.g. "3 of 3 selected". */
  aside?: ReactNode;
}

/** Uppercase section title with a hairline under it, as in the Stitch screens. */
export function SectionHeader({ number, title, aside }: SectionHeaderProps) {
  return (
    <div className="flex items-center justify-between gap-4 border-b border-line pb-3">
      <h2 className="flex items-center gap-2 type-overline text-fg">
        {number !== undefined && (
          <span className="grid size-5 place-items-center rounded-full border border-gold type-label-s text-gold">
            {number}
          </span>
        )}
        {title}
      </h2>
      {aside}
    </div>
  );
}
