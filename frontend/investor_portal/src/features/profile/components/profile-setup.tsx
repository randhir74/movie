"use client";

import { ArrowRight } from "lucide-react";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";

import { ScreenTopBar } from "@filmxfund/shared/components/layout/screen-top-bar";
import { Button } from "@filmxfund/shared/components/ui/button";
import { REDIRECT_QUERY_PARAM, SIGNED_IN_HOME } from "@filmxfund/shared/config/routes";
import { AuthHeading } from "@filmxfund/shared/features/auth/components/auth-heading";
import { HTTP_STATUS } from "@filmxfund/shared/features/auth/errors";
import { getRedirectPathFromLocation } from "@filmxfund/shared/lib/navigation";

import { SETUP_STEP_COUNT } from "../constants";
import { profileContent } from "../content";
import { getProfileErrorMessage } from "../errors";
import { useCreateCreator } from "../hooks";
import { categoriesSchema, type WorkStepOutput } from "../schemas";
import type { Category, Profile } from "../types";
import { AboutYouForm } from "./about-you-form";
import { CategoryPicker } from "./category-picker";
import { SectionHeader } from "./section-header";
import { SetupProgress } from "./setup-progress";
import { StepActions } from "./step-actions";
import { WorkStep } from "./work-step";

const content = profileContent.setup;

type SetupStep = 1 | 2 | 3;

export interface ProfileSetupProps {
  profile: Profile;
  categories: Category[];
}

/**
 * First-login profile setup in three steps. Step 1 is saved when the user
 * continues; steps 2 and 3 are sent together by "Submit for review", which
 * creates the creator application.
 */
export function ProfileSetup({ profile, categories }: ProfileSetupProps) {
  const router = useRouter();
  const [isNavigating, startNavigation] = useTransition();
  const createCreator = useCreateCreator();
  const [step, setStep] = useState<SetupStep>(1);
  const [selectedCategories, setSelectedCategories] = useState<string[]>([]);
  const [categoriesError, setCategoriesError] = useState<string>();

  const goBack = step > 1 ? () => setStep((step - 1) as SetupStep) : undefined;

  const handleCraftContinue = () => {
    const result = categoriesSchema.safeParse(selectedCategories);
    if (!result.success) {
      setCategoriesError(result.error.issues[0]?.message);
      return;
    }
    setStep(3);
  };

  const handleSubmit = (links: WorkStepOutput) => {
    createCreator.mutate(
      {
        categories: selectedCategories,
        social_profiles: links.socialProfiles,
        work_links: links.workLinks,
      },
      {
        onSuccess: () => {
          const destination = getRedirectPathFromLocation(REDIRECT_QUERY_PARAM, SIGNED_IN_HOME);
          startNavigation(() => {
            router.replace(destination);
            router.refresh();
          });
        },
      },
    );
  };

  return (
    <div className="flex flex-1 flex-col gap-8">
      <div className="flex flex-col gap-6">
        <ScreenTopBar
          onBack={goBack}
          backLabel={content.back}
          end={
            <span className="type-overline text-fg-subtle">
              {content.stepLabel(step, SETUP_STEP_COUNT)}
            </span>
          }
        />
        <AuthHeading title={content.title} description={content.description} />
        <SetupProgress currentStep={step} />
      </div>

      <section className="flex flex-col gap-6">
        <SectionHeader
          number={step}
          title={content.stepHeading(step, SETUP_STEP_COUNT, content.stepNames[step - 1])}
        />

        {step === 1 && (
          <AboutYouForm
            profile={profile}
            submitLabel={content.continue}
            submittingLabel={content.saving}
            onSaved={() => setStep(2)}
          />
        )}

        {step === 2 && (
          <div className="flex flex-col gap-8">
            <CategoryPicker
              categories={categories}
              selected={selectedCategories}
              onChange={(selected) => {
                setSelectedCategories(selected);
                setCategoriesError(undefined);
              }}
              error={categoriesError}
            />
            <StepActions onBack={() => setStep(1)}>
              <Button variant="primary" size="lg" block onClick={handleCraftContinue}>
                {content.continue}
                <ArrowRight aria-hidden />
              </Button>
            </StepActions>
          </div>
        )}

        {step === 3 && (
          <WorkStep
            isSubmitting={createCreator.isPending || isNavigating}
            submitError={
              createCreator.error
                ? getProfileErrorMessage(createCreator.error, {
                    [HTTP_STATUS.conflict]: profileContent.errors.alreadyApplied,
                  })
                : undefined
            }
            onBack={() => setStep(2)}
            onSubmit={handleSubmit}
          />
        )}
      </section>
    </div>
  );
}
