import { apiFetch } from "@filmxfund/shared/lib/api/client";

import type { Organization, UpdateOrganizationRequest } from "./types";

/** Browser calls for the partner's own organization (backend cmd/api/main.go). */
export const organizationApi = {
  update: (body: UpdateOrganizationRequest) =>
    apiFetch<Organization>("/partner/organization", { method: "PATCH", body }),
};
