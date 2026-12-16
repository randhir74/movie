/** Mirrors backend/internal/user/dto/auth_dto.go — keep in sync. */

export type AccountStatus = "active" | "suspended" | "deleted";

/** Which contact the login screen asks for. The app uses the mobile number. */
export type LoginContactType = "phone" | "email";

/** The contact an OTP is sent to: one of the two, never both. */
export type OtpContact = { phone_number: string } | { email: string };

export type SendOtpRequest = OtpContact;

export interface SendOtpResponse {
  message: string;
  /** Seconds until the code expires. */
  expires_in: number;
  /** Seconds until another code may be requested. */
  resend_in: number;
}

export type VerifyOtpRequest = OtpContact & { otp: string };

/** The session itself arrives as an HttpOnly cookie, not in the body. */
export interface VerifyOtpResponse {
  is_new_user: boolean;
}

/** Mirrors config.CreatorStatus* in backend/config/constants.go. */
export type CreatorStatus =
  "SUBMITTED" | "CHANGES_REQUESTED" | "APPROVED" | "REJECTED" | "DEACTIVATED" | "REVOKED";

export interface Me {
  user_id: string;
  /** E.164, e.g. "+919876543210". Empty until the user verifies a mobile number. */
  phone_number: string;
  /** Empty until the user verifies an email. */
  email: string;
  /** Empty until the user has finished step 1 of profile setup. */
  username: string;
  first_name: string;
  last_name: string;
  /** Empty until the user uploads a photo. */
  photo_url: string;
  /** Empty until the user applies as a creator. */
  creator_status: CreatorStatus | "";
  status: AccountStatus;
  created_at: string;
}

/** Extra fields the backend adds to OTP error responses. */
export const otpErrorFields = {
  attemptsRemaining: "attempts_remaining",
  resendIn: "resend_in",
} as const;
