import { siteConfig } from "@filmxfund/shared/config/site";

/** Keeps "6-digit" on one line. */
const NON_BREAKING_HYPHEN = "\u2011";

/** User-facing copy for the login screens both portals share. Portal-specific lines are passed in as props. */
export const authContent = {
  brandPanel: {
    quote: {
      beforeHighlight: "Every film starts with someone who ",
      highlight: "believed in it",
      afterHighlight: ".",
    },
    /** Decorative posters; fictional titles. */
    posters: [
      { eyebrow: "Now raising", title: "Salt & Monsoon", credit: "Dir. Ishaan Mehra" },
      { eyebrow: "Now raising", title: "Neon Dhaba", credit: "Dir. Arjun Sethi" },
      { eyebrow: "Feature slate", title: "The Last Projectionist", credit: "Dir. Kavya Nair" },
    ],
  },

  topBar: {
    helpPrefix: "Need help?",
    helpLink: "Contact support",
  },

  footer: {
    copyrightHolder: siteConfig.name,
    allRightsReserved: "All rights reserved.",
    legalNavigationLabel: "Legal",
  },

  legalConsent: {
    beforeLinks: "By continuing, you agree to our ",
    afterLinks: ".",
  },
  /** Joins the Terms and Privacy links inside a sentence. */
  linkSeparator: " and ",

  loginTitle: "Log in or sign up",

  phoneStep: {
    description: (codeLength: number) =>
      `Enter your mobile number to continue. We’ll text you a ${codeLength}${NON_BREAKING_HYPHEN}digit code to confirm it’s you.`,
    phoneLabel: "Mobile number",
    phoneHint: "We’ll send a one-time code by SMS. Standard rates may apply.",
    clearPhone: "Clear mobile number",
    digitCount: (entered: number, total: number) => `${entered} of ${total} digits`,
    submit: "Continue",
    submitting: "Sending code…",
  },

  emailStep: {
    description: (codeLength: number) =>
      `Enter your organization’s email to continue. We’ll email you a ${codeLength}${NON_BREAKING_HYPHEN}digit code to confirm it’s you.`,
    emailLabel: "Work email",
    emailPlaceholder: "you@yourstudio.com",
    emailHint: "Use your organization’s email address. We verify partners by their email domain.",
    submit: "Continue",
    submitting: "Sending code…",
  },

  otpStep: {
    changeContact: { phone: "Change number", email: "Change email" },
    title: "Enter verification code",
    sentToPrefix: (codeLength: number) =>
      `We sent a ${codeLength}${NON_BREAKING_HYPHEN}digit code to `,
    sentToSuffix: ".",
    expiresIn: (minutes: number) =>
      ` It expires in ${minutes} ${minutes === 1 ? "minute" : "minutes"}.`,
    digitLabel: (position: number, total: number) => `Digit ${position} of ${total}`,
    submit: "Verify and continue",
    submitting: "Verifying…",
    noCodePrompt: "Didn’t get a code?",
    resendIn: (countdown: string) => `Resend in ${countdown}`,
    resend: "Resend code",
    resending: "Sending…",
    codeResent: "A new code is on its way.",
  },

  validation: {
    phoneInvalid: (length: number) =>
      `Enter a valid ${length}${NON_BREAKING_HYPHEN}digit mobile number.`,
    emailInvalid: "Enter a valid email address, like you@yourstudio.com.",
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
