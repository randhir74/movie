import { cn } from "@filmxfund/shared/lib/utils";

import { SETUP_STEP_COUNT } from "../constants";
import { profileContent } from "../content";

const content = profileContent.setup;

export interface SetupProgressProps {
  /** 1-based. */
  currentStep: number;
}

/** Thin segmented progress bar: one gold segment per step reached. */
export function SetupProgress({ currentStep }: SetupProgressProps) {
  return (
    <div
      role="progressbar"
      aria-valuemin={1}
      aria-valuemax={SETUP_STEP_COUNT}
      aria-valuenow={currentStep}
      aria-label={content.stepLabel(currentStep, SETUP_STEP_COUNT)}
      className="grid grid-cols-3 gap-2"
    >
      {content.stepNames.map((stepName, index) => (
        <span
          key={stepName}
          className={cn("h-0.5 rounded-full", index < currentStep ? "bg-gold" : "bg-line")}
        />
      ))}
    </div>
  );
}
