import { cva, type VariantProps } from "class-variance-authority";
import { LoaderCircle } from "lucide-react";
import type { ComponentProps } from "react";

import { cn } from "@filmxfund/shared/lib/utils";

/**
 * Maps props to the shared .btn classes in src/styles/components.css (the single
 * source of button styling). Use buttonVariants() to style a <Link> or <a>.
 */
export const buttonVariants = cva("btn", {
  variants: {
    variant: {
      primary: "btn-primary",
      secondary: "btn-secondary",
      tonal: "btn-tonal",
      ghost: "btn-ghost",
    },
    size: {
      lg: "btn-lg",
      md: "",
      sm: "btn-sm",
    },
    block: {
      true: "w-full",
    },
  },
  defaultVariants: { variant: "primary", size: "md" },
});

export type ButtonProps = ComponentProps<"button"> &
  VariantProps<typeof buttonVariants> & {
    /** Shows a spinner and disables the button while an action runs. */
    isLoading?: boolean;
  };

export function Button({
  className,
  variant,
  size,
  block,
  isLoading = false,
  disabled,
  type = "button",
  children,
  ...props
}: ButtonProps) {
  return (
    <button
      type={type}
      className={cn(buttonVariants({ variant, size, block }), className)}
      disabled={disabled || isLoading}
      aria-busy={isLoading || undefined}
      {...props}
    >
      {isLoading && <LoaderCircle aria-hidden className="animate-spin" />}
      {children}
    </button>
  );
}
