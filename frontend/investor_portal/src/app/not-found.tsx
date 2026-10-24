import { NotFoundState } from "@filmxfund/shared/components/layout/not-found-state";

import { investorRoutes } from "@/config/portal";
import { portalContent } from "@/content/portal-content";

export default function NotFound() {
  return (
    <NotFoundState actionHref={investorRoutes.films} actionLabel={portalContent.notFoundAction} />
  );
}
