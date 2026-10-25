import { z } from "zod";

import { NAME_MAX_LENGTH } from "./constants";
import { signupContent } from "./content";

const { validation } = signupContent;

const nameSchema = (requiredMessage: string) =>
  z
    .string()
    .trim()
    .min(1, requiredMessage)
    .max(NAME_MAX_LENGTH, validation.nameTooLong(NAME_MAX_LENGTH));

export const signupFormSchema = z.object({
  firstName: nameSchema(validation.firstNameRequired),
  lastName: nameSchema(validation.lastNameRequired),
  hasAcceptedTerms: z.boolean().refine((accepted) => accepted, validation.consentRequired),
});
export type SignupFormValues = z.infer<typeof signupFormSchema>;
