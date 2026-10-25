import { ArrowRight, Building2 } from "lucide-react";
import Link from "next/link";

import { buttonVariants } from "@filmxfund/shared/components/ui/button";

import { partnerRoutes } from "@/config/portal";

import { organizationContent } from "../content";
import { hasOrganizationDetails } from "../organization";
import { getOrganization } from "../server";

const { reminder } = organizationContent;

/**
 * Dashboard card for a partner who skipped organization setup. Renders nothing
 * once the basics are filled in. Request-time: render inside <Suspense>.
 */
export async function OrganizationReminder() {
  const organization = await getOrganization();
  if (hasOrganizationDetails(organization)) return null;

  return (
    <section className="card flex flex-col gap-5 p-6 sm:flex-row sm:items-center sm:justify-between">
      <div className="flex items-start gap-4">
        <span className="grid size-10 shrink-0 place-items-center rounded-full bg-tint-gold text-gold">
          <Building2 aria-hidden className="size-5" />
        </span>
        <div className="flex flex-col gap-1">
          <h2 className="type-h4 text-fg">{reminder.title}</h2>
          <p className="type-body-s text-fg-muted">{reminder.description}</p>
        </div>
      </div>
      <Link
        href={partnerRoutes.organizationSetup}
        className={buttonVariants({ variant: "secondary" })}
      >
        {reminder.action}
        <ArrowRight aria-hidden />
      </Link>
    </section>
  );
}
