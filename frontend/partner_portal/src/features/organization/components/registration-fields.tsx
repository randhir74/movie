"use client";

import type { UseFormReturn } from "react-hook-form";

import { TextField } from "@filmxfund/shared/components/ui/text-field";

import { organizationContent } from "../content";
import {
  getRegistrationNumberField,
  type OrganizationFormInput,
  type OrganizationFormOutput,
} from "../schemas";
import type { OrganizationType } from "../types";

const { fields } = organizationContent;

/** Registration numbers are typed in capitals; keep the browser from "fixing" them. */
const registrationInputProps = {
  autoCapitalize: "characters",
  autoComplete: "off",
  spellCheck: false,
  inputClassName: "uppercase",
} as const;

export interface RegistrationFieldsProps {
  form: UseFormReturn<OrganizationFormInput, unknown, OrganizationFormOutput>;
  orgType: OrganizationType | "";
}

/** CIN or LLPIN depending on the organization type, then GSTIN for everyone. */
export function RegistrationFields({ form, orgType }: RegistrationFieldsProps) {
  const { errors } = form.formState;
  const registrationNumberField = getRegistrationNumberField(orgType);

  return (
    <>
      {registrationNumberField ? (
        <TextField
          key={registrationNumberField}
          label={fields[registrationNumberField].label}
          placeholder={fields[registrationNumberField].placeholder}
          hint={fields[registrationNumberField].hint}
          error={errors[registrationNumberField]?.message}
          {...registrationInputProps}
          {...form.register(registrationNumberField)}
        />
      ) : (
        <p className="field-hint">
          {orgType ? fields.noRegistrationNumber : fields.chooseTypeFirst}
        </p>
      )}

      <TextField
        label={fields.gstin.label}
        placeholder={fields.gstin.placeholder}
        hint={fields.gstin.hint}
        error={errors.gstin?.message}
        {...registrationInputProps}
        {...form.register("gstin")}
      />
    </>
  );
}
