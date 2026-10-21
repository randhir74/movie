/** Mirrors backend/internal/user/controller/auth_dto.go — keep in sync. */

export type KycStatus = "not_started" | "in_progress" | "under_review" | "verified" | "rejected";
export type AccountStatus = "active" | "suspended" | "deleted";

export interface SendOtpRequest {
  phone_number: string;
}

export interface SendOtpResponse {
  message: string;
  /** Seconds until the code expires. */
  expires_in: number;
  /** Seconds until another code may be requested. */
  resend_in: number;
}

export interface VerifyOtpRequest {
  phone_number: string;
  otp: string;
}

/** The session itself arrives as an HttpOnly cookie, not in the body. */
export interface VerifyOtpResponse {
  is_new_user: boolean;
}

export interface CreateInvestorRequest {
  first_name: string;
  last_name: string;
  email?: string;
}

export interface Me {
  user_type: "investor" | "partner";
  /** E.164, e.g. "+919876543210". */
  phone_number: string;
  kyc_status: KycStatus;
  first_name: string;
  last_name: string;
  status: AccountStatus;
  created_at: string;
}

/** Extra fields the backend adds to OTP error responses. */
export const otpErrorFields = {
  attemptsRemaining: "attempts_remaining",
  resendIn: "resend_in",
} as const;
