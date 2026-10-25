import { requireSession } from "@filmxfund/shared/features/auth/session";

import { PORTAL } from "@/config/portal";

import { getOrganization } from "../server";
import { OrganizationForm } from "./organization-form";

/** Loads the session and organization for the setup form. Request-time: render inside <Suspense>. */
export async function OrganizationSetupGate() {
  const [me, organization] = await Promise.all([requireSession(PORTAL), getOrganization()]);
  return <OrganizationForm organization={organization} verifiedEmail={me.email} />;
}
