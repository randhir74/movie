import { redirect } from "next/navigation";

import { routes } from "@filmxfund/shared/config/routes";

/** The partner portal has no public pages: home is the dashboard (or login). */
export default function HomePage() {
  redirect(routes.dashboard);
}
