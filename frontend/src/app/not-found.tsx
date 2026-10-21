import Link from "next/link";

import { buttonVariants } from "@/components/ui/button";
import { routes } from "@/config/routes";
import { appContent } from "@/content/app-content";

const content = appContent.notFound;

export default function NotFound() {
  return (
    <main className="page-container flex flex-1 flex-col items-start justify-center gap-6 section-y">
      <p className="type-overline text-gold">{content.eyebrow}</p>
      <h1 className="type-display-l">{content.title}</h1>
      <p className="type-body text-fg-muted">{content.description}</p>
      <Link href={routes.films} className={buttonVariants()}>
        {content.action}
      </Link>
    </main>
  );
}
