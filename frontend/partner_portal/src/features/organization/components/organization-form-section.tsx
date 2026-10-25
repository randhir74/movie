import { useId, type ReactNode } from "react";

export interface OrganizationFormSectionProps {
  title: string;
  description: string;
  children: ReactNode;
}

/** One group of fields: title and description on the left (desktop), fields on the right. */
export function OrganizationFormSection({
  title,
  description,
  children,
}: OrganizationFormSectionProps) {
  const titleId = useId();

  return (
    <section
      aria-labelledby={titleId}
      className="grid gap-6 border-t border-line py-8 md:grid-cols-3 md:gap-10"
    >
      <header className="flex flex-col gap-1">
        <h2 id={titleId} className="type-h4 text-fg">
          {title}
        </h2>
        <p className="type-body-s text-fg-muted">{description}</p>
      </header>
      <div className="flex flex-col gap-6 md:col-span-2">{children}</div>
    </section>
  );
}
