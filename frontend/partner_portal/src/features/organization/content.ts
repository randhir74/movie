import type { OrganizationType } from "./types";

/** User-facing copy for the partner's organization setup. */
export const organizationContent = {
  setup: {
    metadataTitle: "Set up your organization",
    verifiedEmail: (email: string) => `${email} verified`,
    title: "Set up your organization",
    description:
      "Tell us about the company behind your films. It takes about two minutes, and every field is optional for now — skip it and finish later from your dashboard.",
    skip: "Skip for now",
    submit: "Save and continue",
    submitting: "Saving…",
    verificationNotice:
      "Saving these details doesn’t submit them for verification. You’ll review them and upload your documents when you start verification.",
  },

  sections: {
    about: {
      title: "About your organization",
      description: "The basics about the company behind your films.",
    },
    registration: {
      title: "Registration",
      description: "Registration numbers help us verify your organization.",
    },
    contact: {
      title: "Contact details",
      description: "Where your organization is registered.",
    },
  },

  fields: {
    orgName: {
      label: "Legal name",
      placeholder: "Lantern Pictures Private Limited",
      hint: "As it appears on your registration certificate.",
    },
    displayName: {
      label: "Display name",
      placeholder: "Lantern Pictures",
      hint: "The name shown on your film proposals.",
    },
    orgType: {
      label: "Organization type",
      options: {
        PRIVATE_LIMITED: "Private limited",
        PUBLIC_LIMITED: "Public limited",
        LLP: "LLP",
        PARTNERSHIP: "Partnership",
        INDIVIDUAL: "Sole proprietor",
        OTHERS: "Other",
      } satisfies Record<OrganizationType, string>,
    },
    chooseTypeFirst: "Choose an organization type above to see which registration number we need.",
    noRegistrationNumber: "No company registration number is needed for this type.",
    cin: {
      label: "Corporate Identification Number (CIN)",
      placeholder: "U12345MH2020PTC123456",
      hint: "21 characters, on your certificate of incorporation.",
    },
    llpin: {
      label: "LLP Identification Number (LLPIN)",
      placeholder: "AAB-1234",
      hint: "On your LLP certificate of incorporation.",
    },
    gstin: {
      label: "GSTIN",
      placeholder: "27ABCDE1234F1Z5",
      hint: "15 characters, if your organization is registered for GST.",
    },
    email: {
      label: "Registered email",
      hint: "Your organization’s email is the one you signed in with.",
    },
    address: {
      label: "Registered address",
      placeholder: "Office, street, city, state and PIN code",
    },
    website: {
      label: "Website",
      placeholder: "lanternpictures.in",
    },
  },

  validation: {
    cinInvalid: "Enter a valid 21-character CIN, like U12345MH2020PTC123456.",
    llpinInvalid: "Enter a valid LLPIN, like AAB-1234.",
    gstinInvalid: "Enter a valid 15-character GSTIN, like 27ABCDE1234F1Z5.",
    websiteInvalid: "Enter a valid website, like lanternpictures.in.",
    requiredOnceSaved: "This was saved before and can’t be left empty. Enter a value.",
  },

  errors: {
    duplicate: (fieldLabel: string) =>
      `This ${fieldLabel} is already registered to another organization. Contact support if it’s yours.`,
    invalid: "Some details aren’t in the expected format. Check them and try again.",
    sessionExpired: "Your session has expired. Please log in again.",
  },

  reminder: {
    title: "Finish setting up your organization",
    description:
      "Add your company details now, or later when you start verification. It doesn’t block anything you do today.",
    action: "Add details",
  },
} as const;
