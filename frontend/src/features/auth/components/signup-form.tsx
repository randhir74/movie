"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert, CircleCheck, Clapperboard, TrendingUp } from "lucide-react";
import type { LucideIcon } from "lucide-react";
import { useRouter } from "next/navigation";
import { useTransition } from "react";
import { useForm } from "react-hook-form";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { ChoiceCard } from "@/components/ui/choice-card";
import { Notice } from "@/components/ui/notice";
import { TextField } from "@/components/ui/text-field";
import { REDIRECT_QUERY_PARAM, routes } from "@/config/routes";
import { getRedirectPathFromLocation } from "@/lib/navigation";

import { ACCOUNT_INTENTS, AUTH_PORTAL, type AccountIntent } from "../constants";
import { authContent } from "../content";
import { getSignupErrorMessage } from "../errors";
import { formatMobileNumber } from "../format";
import { useCreateInvestor } from "../hooks";
import { signupFormSchema, toNationalNumber, type SignupFormValues } from "../schemas";
import { AuthHeading } from "./auth-heading";
import { TermsAndPrivacyLinks } from "./legal-links";

const content = authContent.signup;

const intentIcons: Record<AccountIntent, LucideIcon> = {
  invest: TrendingUp,
  raise: Clapperboard,
};

const defaultValues: SignupFormValues = {
  firstName: "",
  lastName: "",
  email: "",
  // Signup creates an investor account today, so investing is pre-selected.
  intents: ["invest"],
  hasAcceptedTerms: false,
};

export interface SignupFormProps {
  /** Verified number from the session, E.164. */
  phoneNumber: string;
}

/** Step 3 (new numbers only): name, email and intent, then create the account. */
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

  // The intent choice is collected for the UI only until the backend supports it.
  const handleSubmit = form.handleSubmit(({ firstName, lastName, email }) => {
    createInvestor.mutate(
      { first_name: firstName, last_name: lastName, email: email || undefined },
      {
        onSuccess: () => {
          const destination = getRedirectPathFromLocation(
            REDIRECT_QUERY_PARAM,
            routes[AUTH_PORTAL].dashboard,
          );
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

        <TextField
          type="email"
          label={content.emailLabel}
          labelAside={<span className="type-label-s text-fg-subtle">{content.emailOptional}</span>}
          autoComplete="email"
          hint={content.emailHint}
          error={errors.email?.message}
          {...form.register("email")}
        />

        <fieldset className="flex flex-col gap-3">
          <legend className="mb-3 flex flex-col gap-1">
            <span className="field-label">{content.intentLegend}</span>
            <span className="type-body-s text-fg-subtle">{content.intentHint}</span>
          </legend>
          {ACCOUNT_INTENTS.map((intent) => (
            <ChoiceCard
              key={intent}
              icon={intentIcons[intent]}
              title={content.intents[intent].title}
              description={content.intents[intent].description}
              value={intent}
              aria-invalid={Boolean(errors.intents) || undefined}
              {...form.register("intents")}
            />
          ))}
          {errors.intents?.message && (
            <p className="field-error" role="alert">
              <CircleAlert aria-hidden />
              {errors.intents.message}
            </p>
          )}
        </fieldset>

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
