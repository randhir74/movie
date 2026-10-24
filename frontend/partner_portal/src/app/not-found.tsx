import { NotFoundState } from "@filmxfund/shared/components/layout/not-found-state";
import { routes } from "@filmxfund/shared/config/routes";

import { portalContent } from "@/content/portal-content";

export default function NotFound() {
  return <NotFoundState actionHref={routes.dashboard} actionLabel={portalContent.notFoundAction} />;
}
