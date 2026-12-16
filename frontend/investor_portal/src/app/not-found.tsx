import { routes } from "@filmxfund/shared/config/routes";
import { NotFoundState } from "@filmxfund/shared/components/layout/not-found-state";

import { siteContent } from "@/content/site-content";

export default function NotFound() {
  return <NotFoundState actionHref={routes.home} actionLabel={siteContent.notFoundAction} />;
}
