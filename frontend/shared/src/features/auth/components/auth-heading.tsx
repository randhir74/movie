import type { ReactNode } from "react";

export interface AuthHeadingProps {
  title: string;
  description: ReactNode;
}

/** Serif title and a muted line under it. */
export function AuthHeading({ title, description }: AuthHeadingProps) {
  return (
    <header className="flex flex-col gap-2">
      <h1 className="type-h1 text-fg">{title}</h1>
      <p className="type-body text-fg-muted">{description}</p>
    </header>
  );
}
