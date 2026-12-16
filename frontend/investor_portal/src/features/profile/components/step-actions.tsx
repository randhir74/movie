import type { ReactNode } from "react";

import { Button } from "@filmxfund/shared/components/ui/button";

import { profileContent } from "../content";

export interface StepActionsProps {
  /** The primary, full-width button. */
  children: ReactNode;
  /** Shows a quiet "Back" under the primary button. */
  onBack?: () => void;
  isBackDisabled?: boolean;
}

/** Full-width primary action with an optional "Back" under it. */
export function StepActions({ children, onBack, isBackDisabled = false }: StepActionsProps) {
  return (
    <div className="flex flex-col gap-2 pt-2">
      {children}
      {onBack && (
        <Button variant="ghost" size="lg" block onClick={onBack} disabled={isBackDisabled}>
          {profileContent.setup.back}
        </Button>
      )}
    </div>
  );
}
