import { ArrowLeft } from "lucide-react";
import type { ReactNode } from "react";

import { Logo } from "@filmxfund/shared/components/brand/logo";

export interface ScreenTopBarProps {
  /** Shows a back button on the left and centres the wordmark. */
  onBack?: () => void;
  backLabel?: string;
  /** Small text or actions on the right. */
  end?: ReactNode;
}

/**
 * Top of a single-column screen: the wordmark on its own, or a back button
 * with the wordmark centred.
 */
export function ScreenTopBar({ onBack, backLabel, end }: ScreenTopBarProps) {
  if (!onBack) {
    return (
      <div className="flex h-12 items-center justify-between gap-4">
        <Logo />
        {end}
      </div>
    );
  }
  return (
    <div className="grid h-12 grid-cols-[1fr_auto_1fr] items-center gap-4">
      <button
        type="button"
        onClick={onBack}
        aria-label={backLabel}
        className="grid size-10 place-items-center rounded-md bg-surface text-fg transition-colors hover:bg-elevated"
      >
        <ArrowLeft aria-hidden className="size-5" />
      </button>
      <Logo />
      <div className="flex justify-end">{end}</div>
    </div>
  );
}
