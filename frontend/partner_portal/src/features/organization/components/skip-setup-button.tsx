"use client";

import { Button, type ButtonProps } from "@filmxfund/shared/components/ui/button";

import { organizationContent } from "../content";
import { useContinueToDestination } from "../use-continue-to-destination";

export type SkipSetupButtonProps = Pick<ButtonProps, "size" | "className" | "disabled">;

/** Leaves organization setup without saving; the details can be added later. */
export function SkipSetupButton({ size, className, disabled }: SkipSetupButtonProps) {
  const { continueToDestination, isNavigating } = useContinueToDestination();

  return (
    <Button
      variant="ghost"
      size={size}
      className={className}
      disabled={disabled}
      isLoading={isNavigating}
      onClick={continueToDestination}
    >
      {organizationContent.setup.skip}
    </Button>
  );
}
