import type { Portal } from "@/config/routes";

/**
 * Login is shared by both portals in the backend, but only the investor portal
 * exists today. Switch here when partner auth ships.
 */
export const AUTH_PORTAL: Portal = "investor";

/** India only for now (backend utils/phone.go defaults to +91). */
export const COUNTRY_DIALING_CODE = "+91";
export const COUNTRY_FLAG = "🇮🇳";
export const MOBILE_NUMBER_LENGTH = 10;
/** Indian mobiles start with 6, 7, 8 or 9. */
export const MOBILE_NUMBER_FIRST_DIGITS = "6789";
/** Shown as "98765 43210". */
export const MOBILE_NUMBER_GROUP_SIZE = 5;

/** Mirrors config.OTPDigits in the backend. */
export const OTP_LENGTH = 6;

/** Mirror the binding limits in backend controller/auth_dto.go. */
export const NAME_MAX_LENGTH = 100;
export const EMAIL_MAX_LENGTH = 255;

/** How a new user plans to use FilmXFund. Not sent to the backend yet. */
export const ACCOUNT_INTENTS = ["invest", "raise"] as const;
export type AccountIntent = (typeof ACCOUNT_INTENTS)[number];
