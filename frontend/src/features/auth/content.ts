import { siteConfig } from "@/config/site";

/** Keeps "6-digit" on one line. */
const NON_BREAKING_HYPHEN = "\u2011";

/** All user-facing copy for login and signup. */
export const authContent = {
  brandPanel: {
    quote: {
      beforeHighlight: "Every film starts with someone who ",
      highlight: "believed in it",
      afterHighlight: ".",
    },
    riskNote: "Film investments carry risk, including loss of capital. Returns are not guaranteed.",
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

  phoneStep: {
    title: "Log in or sign up",
    description: (codeLength: number) =>
      `Enter your mobile number to continue. We’ll text you a ${codeLength}${NON_BREAKING_HYPHEN}digit code to confirm it’s you.`,
    phoneLabel: "Mobile number",
    phoneHint: "We’ll send a one-time code by SMS. Standard rates may apply.",
    clearPhone: "Clear mobile number",
    digitCount: (entered: number, total: number) => `${entered} of ${total} digits`,
    submit: "Continue",
    submitting: "Sending code…",
    newUserNotice:
      "New to FilmXFund? Use the same button — if your number isn’t registered, we’ll help you create an account after verification.",
  },

  otpStep: {
    changeNumber: "Change number",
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

  signup: {
    verifiedPhone: (phoneNumber: string) => `${phoneNumber} verified`,
    title: "Create your account",
    description:
      "This number isn’t registered yet. Tell us a little about yourself to finish signing up.",
    firstNameLabel: "First name",
    lastNameLabel: "Last name",
    nameHint: "As it appears on your PAN card — we’ll use it for verification later.",
    emailLabel: "Email address",
    emailOptional: "Optional",
    emailHint: "We’ll send a link to verify this address.",
    intentLegend: "How will you use FilmXFund?",
    intentHint: "Choose one or both — you can add the other later from Settings.",
    intents: {
      invest: {
        title: "Invest in films",
        description: "Discover reviewed projects and back the ones you believe in.",
      },
      raise: {
        title: "Raise funds for a film",
        description: "Set up your production company and submit a proposal for review.",
      },
    },
    consentBeforeLinks: "I agree to the ",
    consentAfterLinks: ", and confirm I am 18 or older.",
    submit: "Create account",
    submitting: "Creating account…",
  },

  validation: {
    phoneInvalid: (length: number) =>
      `Enter a valid ${length}${NON_BREAKING_HYPHEN}digit mobile number.`,
    otpIncomplete: (length: number) => `Enter the ${length}${NON_BREAKING_HYPHEN}digit code.`,
    firstNameRequired: "Enter your first name.",
    lastNameRequired: "Enter your last name.",
    nameTooLong: (maximum: number) => `Use ${maximum} characters or fewer.`,
    emailInvalid: "Enter a valid email address, like name@example.com.",
    intentRequired: "Choose at least one option.",
    consentRequired: "Please accept the terms to continue.",
  },

  errors: {
    otpIncorrect: (attemptsRemaining: number) =>
      `That code is incorrect. You have ${attemptsRemaining} ${attemptsRemaining === 1 ? "attempt" : "attempts"} left.`,
    otpExpired:
      "This code has expired or was entered incorrectly too many times. Request a new code.",
    resendWait: (seconds: number) =>
      `Please wait ${seconds} seconds before requesting another code.`,
    accountInactive: "This account isn’t active. Contact support for help.",
    emailInUse: "That email address is already used by another account.",
    sessionExpired: "Your session has expired. Please log in again.",
    generic: "Something went wrong on our side. Please try again.",
  },
} as const;
