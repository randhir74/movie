import type { ReactNode } from "react";

export interface AuthHeadingProps {
  /** Optional element above the title, e.g. a status badge. */
  eyebrow?: ReactNode;
  title: string;
  description: ReactNode;
}

/** Title block shared by every auth step. */
export function AuthHeading({ eyebrow, title, description }: AuthHeadingProps) {
  return (
    <header className="flex flex-col items-start gap-3">
      {eyebrow}
      <h1 className="type-h1 text-fg">{title}</h1>
      <p className="type-body-l text-fg-muted">{description}</p>
    </header>
  );
}
