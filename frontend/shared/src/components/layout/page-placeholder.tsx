import { appContent } from "@filmxfund/shared/content/app-content";

export interface PagePlaceholderProps {
  title: string;
  note?: string;
}

/** Temporary stand-in for screens that haven't been built yet. */
export function PagePlaceholder({ title, note }: PagePlaceholderProps) {
  return (
    <section className="page-container flex flex-1 flex-col justify-center gap-3 section-y">
      <p className="type-overline text-gold">{appContent.placeholder.eyebrow}</p>
      <h1 className="type-display-l">{title}</h1>
      {note && <p className="max-w-reading type-body-l text-fg-muted">{note}</p>}
    </section>
  );
}
