"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert, CircleCheck } from "lucide-react";
import { useRouter } from "next/navigation";
import { useTransition } from "react";
import { useForm } from "react-hook-form";

import { Badge } from "@filmxfund/shared/components/ui/badge";
import { Button } from "@filmxfund/shared/components/ui/button";
import { Checkbox } from "@filmxfund/shared/components/ui/checkbox";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { TextField } from "@filmxfund/shared/components/ui/text-field";
import { REDIRECT_QUERY_PARAM, routes } from "@filmxfund/shared/config/routes";
import { AuthHeading } from "@filmxfund/shared/features/auth/components/auth-heading";
import { TermsAndPrivacyLinks } from "@filmxfund/shared/features/auth/components/legal-links";
import { formatMobileNumber } from "@filmxfund/shared/features/auth/format";
import { toNationalNumber } from "@filmxfund/shared/features/auth/schemas";
import { getRedirectPathFromLocation } from "@filmxfund/shared/lib/navigation";

import { signupContent as content } from "../content";
import { getSignupErrorMessage } from "../errors";
import { useCreateInvestor } from "../hooks";
import { signupFormSchema, type SignupFormValues } from "../schemas";

const defaultValues: SignupFormValues = {
  firstName: "",
  lastName: "",
  hasAcceptedTerms: false,
};

export interface SignupFormProps {
  /** Verified number from the session, E.164. */
  phoneNumber: string;
}

/** Step 3 (new numbers only): name, then create the account. Email is added later, once verified. */
export function SignupForm({ phoneNumber }: SignupFormProps) {
  const router = useRouter();
  const [isNavigating, startNavigation] = useTransition();
  const createInvestor = useCreateInvestor();
  const form = useForm<SignupFormValues>({
    resolver: zodResolver(signupFormSchema),
    defaultValues,
  });
  const { errors } = form.formState;
  const isSubmitting = createInvestor.isPending || isNavigating;

  const handleSubmit = form.handleSubmit(({ firstName, lastName }) => {
    createInvestor.mutate(
      { first_name: firstName, last_name: lastName },
      {
        onSuccess: () => {
          const destination = getRedirectPathFromLocation(REDIRECT_QUERY_PARAM, routes.dashboard);
          startNavigation(() => router.replace(destination));
        },
      },
    );
  });

  return (
    <div className="flex flex-col gap-8">
      <AuthHeading
        eyebrow={
          <Badge tone="positive" icon={CircleCheck}>
            {content.verifiedPhone(formatMobileNumber(toNationalNumber(phoneNumber)))}
          </Badge>
        }
        title={content.title}
        description={content.description}
      />

      <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-6">
        <div className="flex flex-col gap-2">
          <div className="grid gap-4 sm:grid-cols-2">
            <TextField
              label={content.firstNameLabel}
              autoComplete="given-name"
              error={errors.firstName?.message}
              {...form.register("firstName")}
            />
            <TextField
              label={content.lastNameLabel}
              autoComplete="family-name"
              error={errors.lastName?.message}
              {...form.register("lastName")}
            />
          </div>
          <p className="field-hint">{content.nameHint}</p>
        </div>

        <div className="flex flex-col gap-2">
          <Checkbox
            label={
              <>
                {content.consentBeforeLinks}
                <TermsAndPrivacyLinks />
                {content.consentAfterLinks}
              </>
            }
            aria-invalid={Boolean(errors.hasAcceptedTerms) || undefined}
            {...form.register("hasAcceptedTerms")}
          />
          {errors.hasAcceptedTerms?.message && (
            <p className="field-error" role="alert">
              <CircleAlert aria-hidden />
              {errors.hasAcceptedTerms.message}
            </p>
          )}
        </div>

        {createInvestor.error && (
          <Notice tone="danger" icon={CircleAlert} role="alert">
            {getSignupErrorMessage(createInvestor.error)}
          </Notice>
        )}

        <Button type="submit" variant="primary" size="lg" block isLoading={isSubmitting}>
          {isSubmitting ? content.submitting : content.submit}
          {!isSubmitting && <ArrowRight aria-hidden />}
        </Button>
      </form>
    </div>
  );
}
