import Link from "next/link";

import { buttonVariants } from "@filmxfund/shared/components/ui/button";
import { appContent } from "@filmxfund/shared/content/app-content";

const content = appContent.notFound;

export interface NotFoundStateProps {
  /** Where the recovery button goes; each portal has its own best next page. */
  actionHref: string;
  actionLabel: string;
}

/** Body of each app's not-found page. */
export function NotFoundState({ actionHref, actionLabel }: NotFoundStateProps) {
  return (
    <main className="page-container flex flex-1 flex-col items-start justify-center gap-6 section-y">
      <p className="type-overline text-gold">{content.eyebrow}</p>
      <h1 className="type-display-l">{content.title}</h1>
      <p className="type-body text-fg-muted">{content.description}</p>
      <Link href={actionHref} className={buttonVariants()}>
        {actionLabel}
      </Link>
    </main>
  );
}
