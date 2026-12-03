import { apiFetch } from "@filmxfund/shared/lib/api/client";

import type {
  Me,
  SendOtpRequest,
  SendOtpResponse,
  VerifyOtpRequest,
  VerifyOtpResponse,
} from "./types";

/** Browser calls for the auth endpoints in backend/cmd/api/main.go. */
export const authApi = {
  sendOtp: (body: SendOtpRequest) =>
    apiFetch<SendOtpResponse>("/auth/otp/send", { method: "POST", body }),

  verifyOtp: (body: VerifyOtpRequest) =>
    apiFetch<VerifyOtpResponse>("/auth/otp/verify", { method: "POST", body }),

  logout: () => apiFetch<{ message: string }>("/auth/logout", { method: "POST" }),

  me: () => apiFetch<Me>("/me"),
};
