/** User-facing copy for completing investor signup. */
export const signupContent = {
  verifiedPhone: (phoneNumber: string) => `${phoneNumber} verified`,
  title: "Create your account",
  description:
    "This number isn’t registered yet. Tell us a little about yourself to finish signing up.",
  firstNameLabel: "First name",
  lastNameLabel: "Last name",
  nameHint: "As it appears on your PAN card — we’ll use it for verification later.",
  consentBeforeLinks: "I agree to the ",
  consentAfterLinks: ", and confirm I am 18 or older.",
  submit: "Create account",
  submitting: "Creating account…",

  validation: {
    firstNameRequired: "Enter your first name.",
    lastNameRequired: "Enter your last name.",
    nameTooLong: (maximum: number) => `Use ${maximum} characters or fewer.`,
    consentRequired: "Please accept the terms to continue.",
  },

  errors: {
    profileExists: "Your details are already saved. Continue to your dashboard.",
    sessionExpired: "Your session has expired. Please log in again.",
  },
} as const;
