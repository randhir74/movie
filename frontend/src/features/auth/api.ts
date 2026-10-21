import { apiFetch } from "@/lib/api/client";
import type { Portal } from "@/config/routes";

import type {
  CreateInvestorRequest,
  Me,
  SendOtpRequest,
  SendOtpResponse,
  VerifyOtpRequest,
  VerifyOtpResponse,
} from "./types";

/** Browser calls for the auth endpoints in backend/cmd/api/main.go. */
export const authApi = {
  sendOtp: (portal: Portal, body: SendOtpRequest) =>
    apiFetch<SendOtpResponse>(`/${portal}/auth/otp/send`, { method: "POST", body }),

  verifyOtp: (portal: Portal, body: VerifyOtpRequest) =>
    apiFetch<VerifyOtpResponse>(`/${portal}/auth/otp/verify`, { method: "POST", body }),

  logout: (portal: Portal) =>
    apiFetch<{ message: string }>(`/${portal}/auth/logout`, { method: "POST" }),

  me: (portal: Portal) => apiFetch<Me>(`/${portal}/me`),

  /** Completes signup for a new number after OTP verification. Callable once. */
  createInvestor: (body: CreateInvestorRequest) =>
    apiFetch<Me>("/investor/user", { method: "POST", body }),
};
