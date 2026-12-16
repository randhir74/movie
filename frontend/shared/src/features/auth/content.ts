/** Keeps "6-digit" on one line. */
const NON_BREAKING_HYPHEN = "‑";

/** User-facing copy for the login screens. */
export const authContent = {
  legalConsent: {
    beforeLinks: "By continuing you agree to our ",
    afterLinks: ".",
  },
  /** Joins the Terms and Privacy links inside a sentence. */
  linkSeparator: " and ",

  loginTitle: "Join as a creator",

  phoneStep: {
    description: "Showcase your work, get discovered and find opportunities in film.",
    phoneLabel: "Mobile number",
    countryLabel: "Country code",
    phonePlaceholder: "98765 43210",
    clearPhone: "Clear mobile number",
    submit: "Continue",
    submitting: "Sending code…",
    codeNote: (codeLength: number) =>
      `We’ll send a ${codeLength}${NON_BREAKING_HYPHEN}digit code to verify your number.`,
  },

  emailStep: {
    description: "Showcase your work, get discovered and find opportunities in film.",
    emailLabel: "Email",
    emailPlaceholder: "you@example.com",
    submit: "Continue",
    submitting: "Sending code…",
    codeNote: (codeLength: number) =>
      `We’ll send a ${codeLength}${NON_BREAKING_HYPHEN}digit code to verify your email.`,
  },

  otpStep: {
    back: "Back",
    changeContact: { phone: "Change number", email: "Change email" },
    title: "Enter the code",
    sentTo: (contact: string) => `Sent to ${contact}`,
    digitLabel: (position: number, total: number) => `Digit ${position} of ${total}`,
    submit: "Verify",
    submitting: "Verifying…",
    resendIn: (countdown: string) => `Resend code in ${countdown}`,
    resend: "Resend code",
    resending: "Sending…",
    codeResent: "A new code is on its way.",
    expiresIn: (minutes: number) =>
      `The code expires in ${minutes} ${minutes === 1 ? "minute" : "minutes"}.`,
  },

  validation: {
    phoneInvalid: (length: number) =>
      `Enter a valid ${length}${NON_BREAKING_HYPHEN}digit mobile number`,
    phoneNotAccepted: "We can’t use this number. Check it, or choose a different country code.",
    emailInvalid: "Enter a valid email address, like you@example.com.",
    otpIncomplete: (length: number) => `Enter the ${length}${NON_BREAKING_HYPHEN}digit code.`,
  },

  errors: {
    otpIncorrect: (attemptsRemaining: number) =>
      `That code is incorrect. You have ${attemptsRemaining} ${attemptsRemaining === 1 ? "attempt" : "attempts"} left.`,
    otpExpired:
      "This code has expired or was entered incorrectly too many times. Request a new code.",
    resendWait: (seconds: number) =>
      `Please wait ${seconds} seconds before requesting another code.`,
    accountInactive: "This account isn’t active. Contact support for help.",
    generic: "Something went wrong on our side. Please try again.",
  },
} as const;
