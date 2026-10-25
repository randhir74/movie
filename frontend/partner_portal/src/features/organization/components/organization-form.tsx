"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert, CircleCheck, Info, Lock } from "lucide-react";
import { useMemo } from "react";
import { Controller, useForm, useWatch } from "react-hook-form";

import { Badge } from "@filmxfund/shared/components/ui/badge";
import { Button } from "@filmxfund/shared/components/ui/button";
import { ChoiceChipGroup } from "@filmxfund/shared/components/ui/choice-chip-group";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { TextareaField } from "@filmxfund/shared/components/ui/textarea-field";
import { TextField } from "@filmxfund/shared/components/ui/text-field";
import { AuthHeading } from "@filmxfund/shared/features/auth/components/auth-heading";

import { ORGANIZATION_TYPES } from "../constants";
import { organizationContent } from "../content";
import { getOrganizationSaveError } from "../errors";
import { useUpdateOrganization } from "../hooks";
import {
  createOrganizationFormSchema,
  toOrganizationFormValues,
  toUpdateOrganizationRequest,
  type OrganizationFormInput,
  type OrganizationFormOutput,
} from "../schemas";
import type { Organization } from "../types";
import { useContinueToDestination } from "../use-continue-to-destination";
import { OrganizationFormSection } from "./organization-form-section";
import { RegistrationFields } from "./registration-fields";
import { SkipSetupButton } from "./skip-setup-button";

const { setup, sections, fields } = organizationContent;

const organizationTypeOptions = ORGANIZATION_TYPES.map((type) => ({
  value: type.value,
  label: fields.orgType.options[type.value],
}));

export interface OrganizationFormProps {
  organization: Organization;
  /** The partner's verified login email. */
  verifiedEmail: string;
}

/**
 * Organization details, every field optional (ORG-015). Shown to new partners
 * after their first login and reachable later from the dashboard. Saving sends
 * only what changed; skipping saves nothing.
 */
export function OrganizationForm({ organization, verifiedEmail }: OrganizationFormProps) {
  const updateOrganization = useUpdateOrganization();
  const { continueToDestination, isNavigating } = useContinueToDestination();
  const schema = useMemo(() => createOrganizationFormSchema(organization), [organization]);
  const form = useForm<OrganizationFormInput, unknown, OrganizationFormOutput>({
    resolver: zodResolver(schema),
    defaultValues: toOrganizationFormValues(organization),
  });
  const { errors } = form.formState;
  const orgType = useWatch({ control: form.control, name: "orgType" });
  const isBusy = updateOrganization.isPending || isNavigating;

  const saveError = updateOrganization.error && getOrganizationSaveError(updateOrganization.error);
  const formErrorMessage = saveError && saveError.field === null ? saveError.message : undefined;

  const handleSubmit = form.handleSubmit((values) => {
    const request = toUpdateOrganizationRequest(values, organization);
    if (Object.keys(request).length === 0) {
      continueToDestination();
      return;
    }
    updateOrganization.mutate(request, {
      onSuccess: continueToDestination,
      onError: (error) => {
        const { field, message } = getOrganizationSaveError(error);
        if (field) form.setError(field, { message }, { shouldFocus: true });
      },
    });
  });

  return (
    <div className="flex flex-col gap-10">
      <div className="max-w-reading">
        <AuthHeading
          eyebrow={
            <Badge tone="positive" icon={CircleCheck}>
              {setup.verifiedEmail(verifiedEmail)}
            </Badge>
          }
          title={setup.title}
          description={setup.description}
        />
      </div>

      <form noValidate onSubmit={handleSubmit} className="flex flex-col">
        <OrganizationFormSection {...sections.about}>
          <TextField
            label={fields.orgName.label}
            placeholder={fields.orgName.placeholder}
            hint={fields.orgName.hint}
            autoComplete="organization"
            error={errors.orgName?.message}
            {...form.register("orgName")}
          />
          <TextField
            label={fields.displayName.label}
            placeholder={fields.displayName.placeholder}
            hint={fields.displayName.hint}
            error={errors.displayName?.message}
            {...form.register("displayName")}
          />
          <Controller
            control={form.control}
            name="orgType"
            render={({ field }) => (
              <ChoiceChipGroup
                legend={fields.orgType.label}
                name={field.name}
                options={organizationTypeOptions}
                value={field.value}
                onValueChange={field.onChange}
                error={errors.orgType?.message}
              />
            )}
          />
        </OrganizationFormSection>

        <OrganizationFormSection {...sections.registration}>
          <RegistrationFields form={form} orgType={orgType} />
        </OrganizationFormSection>

        <OrganizationFormSection {...sections.contact}>
          <div className="flex flex-col gap-2">
            <p className="field-label">{fields.email.label}</p>
            <p className="field-static">
              <Lock aria-hidden />
              <span className="truncate">{organization.email || verifiedEmail}</span>
            </p>
            <p className="field-hint">{fields.email.hint}</p>
          </div>
          <TextareaField
            label={fields.address.label}
            placeholder={fields.address.placeholder}
            autoComplete="street-address"
            error={errors.address?.message}
            {...form.register("address")}
          />
          <TextField
            label={fields.website.label}
            placeholder={fields.website.placeholder}
            type="url"
            inputMode="url"
            autoComplete="url"
            error={errors.website?.message}
            {...form.register("website")}
          />
        </OrganizationFormSection>

        <div className="flex flex-col gap-6 border-t border-line pt-8">
          <Notice icon={Info}>{setup.verificationNotice}</Notice>
          {formErrorMessage && (
            <Notice tone="danger" icon={CircleAlert} role="alert">
              {formErrorMessage}
            </Notice>
          )}
          <div className="flex flex-col-reverse gap-3 sm:flex-row sm:items-center sm:justify-between">
            <SkipSetupButton size="lg" disabled={isBusy} />
            <Button type="submit" variant="primary" size="lg" isLoading={isBusy}>
              {isBusy ? setup.submitting : setup.submit}
              {!isBusy && <ArrowRight aria-hidden />}
            </Button>
          </div>
        </div>
      </form>
    </div>
  );
}
