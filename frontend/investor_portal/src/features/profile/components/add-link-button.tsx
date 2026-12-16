import { Plus } from "lucide-react";

import { Button } from "@filmxfund/shared/components/ui/button";

export interface AddLinkButtonProps {
  label: string;
  /** Without onClick the button submits its form. */
  onClick?: () => void;
}

/** Gold "+ Add another …" text button under a list of links. */
export function AddLinkButton({ label, onClick }: AddLinkButtonProps) {
  return (
    <Button
      type={onClick ? "button" : "submit"}
      variant="ghost"
      size="sm"
      className="-ml-3 self-start text-gold hover:text-gold-hover"
      onClick={onClick}
    >
      <Plus aria-hidden />
      {label}
    </Button>
  );
}
