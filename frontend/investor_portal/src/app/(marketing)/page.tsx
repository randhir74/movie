import { ArrowRight } from "lucide-react";
import Link from "next/link";

import { buttonVariants } from "@filmxfund/shared/components/ui/button";
import { routes } from "@filmxfund/shared/config/routes";

import { siteContent } from "@/content/site-content";

const content = siteContent.landing;

export default function LandingPage() {
  return (
    <section className="page-container flex flex-1 flex-col justify-center gap-6 section-y">
      <h1 className="type-display-l">{content.title}</h1>
      <p className="max-w-reading type-body-l text-fg-muted">{content.note}</p>
      <Link href={routes.login} className={buttonVariants({ size: "lg", className: "self-start" })}>
        {content.joinAsCreator}
        <ArrowRight aria-hidden />
      </Link>
    </section>
  );
}
