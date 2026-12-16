"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert, Info } from "lucide-react";
import { useFieldArray, useForm } from "react-hook-form";

import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";

import { DEFAULT_SOCIAL_PLATFORM, MAX_SOCIAL_PROFILES, MAX_WORK_LINKS } from "../constants";
import { profileContent } from "../content";
import { workStepSchema, type WorkStepInput, type WorkStepOutput } from "../schemas";
import { AddLinkButton } from "./add-link-button";
import { LinkListHeader } from "./link-list-header";
import { SocialProfileFields } from "./social-profile-fields";
import { StepActions } from "./step-actions";
import { WorkLinkFields } from "./work-link-fields";

const content = profileContent.work;

const emptySocialProfile = { platform: DEFAULT_SOCIAL_PLATFORM, url: "" };
const emptyWorkLink = { url: "", title: "" };

export interface WorkStepProps {
  isSubmitting: boolean;
  submitError?: string;
  onBack: () => void;
  onSubmit: (links: WorkStepOutput) => void;
}

/** Step 3 of profile setup: social profiles and links to the creator's best work. */
export function WorkStep({ isSubmitting, submitError, onBack, onSubmit }: WorkStepProps) {
  const form = useForm<WorkStepInput, unknown, WorkStepOutput>({
    resolver: zodResolver(workStepSchema),
    defaultValues: { socialProfiles: [emptySocialProfile], workLinks: [emptyWorkLink] },
  });
  const socialProfiles = useFieldArray({ control: form.control, name: "socialProfiles" });
  const workLinks = useFieldArray({ control: form.control, name: "workLinks" });
  const { errors } = form.formState;
  const errorMessage = errors.root?.message ?? submitError;

  return (
    <form noValidate onSubmit={form.handleSubmit(onSubmit)} className="flex flex-col gap-8">
      <section className="flex flex-col gap-3">
        <LinkListHeader
          title={content.socialTitle}
          count={content.addedCount(socialProfiles.fields.length)}
        />
        {socialProfiles.fields.map((field, index) => (
          <SocialProfileFields
            key={field.id}
            platformProps={form.register(`socialProfiles.${index}.platform`)}
            urlProps={form.register(`socialProfiles.${index}.url`)}
            urlError={errors.socialProfiles?.[index]?.url?.message}
            onRemove={() => socialProfiles.remove(index)}
          />
        ))}
        {socialProfiles.fields.length < MAX_SOCIAL_PROFILES && (
          <AddLinkButton
            label={content.addProfile}
            onClick={() => socialProfiles.append(emptySocialProfile)}
          />
        )}
        <p className="field-hint">{content.socialHint}</p>
      </section>

      <section className="flex flex-col gap-3">
        <LinkListHeader
          title={content.workTitle}
          count={content.linkCount(workLinks.fields.length, MAX_WORK_LINKS)}
        />
        {workLinks.fields.map((field, index) => (
          <WorkLinkFields
            key={field.id}
            heading={content.workLinkLabel(index + 1)}
            urlProps={form.register(`workLinks.${index}.url`)}
            urlError={errors.workLinks?.[index]?.url?.message}
            titleProps={form.register(`workLinks.${index}.title`)}
            titleError={errors.workLinks?.[index]?.title?.message}
            onRemove={() => workLinks.remove(index)}
          />
        ))}
        {workLinks.fields.length < MAX_WORK_LINKS && (
          <AddLinkButton
            label={content.addWorkLink}
            onClick={() => workLinks.append(emptyWorkLink)}
          />
        )}
        <p className="field-hint">{content.workHint}</p>
      </section>

      <Notice icon={Info}>{content.reviewNotice}</Notice>

      {errorMessage && (
        <Notice tone="danger" icon={CircleAlert} role="alert">
          {errorMessage}
        </Notice>
      )}

      <StepActions onBack={onBack} isBackDisabled={isSubmitting}>
        <Button type="submit" variant="primary" size="lg" block isLoading={isSubmitting}>
          {isSubmitting ? profileContent.setup.submitting : profileContent.setup.submit}
          {!isSubmitting && <ArrowRight aria-hidden />}
        </Button>
      </StepActions>
    </form>
  );
}
