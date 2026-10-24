import type { Me } from "@filmxfund/shared/features/auth/types";
import { apiFetch } from "@filmxfund/shared/lib/api/client";

import type { CreateInvestorRequest } from "./types";

/** Browser calls for investor signup (backend cmd/api/main.go). */
export const signupApi = {
  /** Completes signup for a new number after OTP verification. Callable once. */
  createInvestor: (body: CreateInvestorRequest) =>
    apiFetch<Me>("/investor/user", { method: "POST", body }),
};
