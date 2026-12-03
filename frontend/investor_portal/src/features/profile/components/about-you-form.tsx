"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { ArrowRight, CircleAlert, CircleCheck } from "lucide-react";
import { Controller, useForm, useWatch } from "react-hook-form";

import { HTTP_STATUS } from "@filmxfund/shared/features/auth/errors";
import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { TextareaField } from "@filmxfund/shared/components/ui/textarea-field";
import { TextField } from "@filmxfund/shared/components/ui/text-field";

import { BIO_MAX_LENGTH } from "../constants";
import { profileContent } from "../content";
import { getProfileErrorMessage, hasStatus } from "../errors";
import { useUpdateUser } from "../hooks";
import { aboutYouSchema, type AboutYouInput, type AboutYouOutput } from "../schemas";
import type { Profile } from "../types";
import { PhotoPicker } from "./photo-picker";
import { StepActions } from "./step-actions";
import { UsernameField } from "./username-field";

const content = profileContent.aboutYou;

export interface AboutYouFormProps {
  profile: Profile;
  submitLabel: string;
  submittingLabel: string;
  /** Called after the details are saved, e.g. to move to the next setup step. */
  onSaved?: () => void;
  /** Shows "Details saved." after a save (edit profile). */
  showSavedNotice?: boolean;
}

/** Photo, name, username and bio: step 1 of profile setup, and part of edit profile. */
export function AboutYouForm({
  profile,
  submitLabel,
  submittingLabel,
  onSaved,
  showSavedNotice = false,
}: AboutYouFormProps) {
  const updateUser = useUpdateUser();
  const form = useForm<AboutYouInput, unknown, AboutYouOutput>({
    resolver: zodResolver(aboutYouSchema),
    defaultValues: {
      firstName: profile.first_name,
      lastName: profile.last_name,
      username: profile.username,
      bio: profile.bio,
    },
  });
  const { errors, isDirty } = form.formState;
  const [firstName, bio] = useWatch({ control: form.control, name: ["firstName", "bio"] });
  // A 409 here means the username is taken; it is shown on the username field.
  const isUsernameTaken = hasStatus(updateUser.error, HTTP_STATUS.conflict);

  const handleSubmit = form.handleSubmit((values) => {
    updateUser.mutate(
      {
        first_name: values.firstName,
        last_name: values.lastName,
        username: values.username,
        bio: values.bio,
      },
      {
        onSuccess: () => {
          form.reset(values);
          onSaved?.();
        },
        onError: (error) => {
          if (hasStatus(error, HTTP_STATUS.conflict)) {
            form.setError("username", { message: profileContent.errors.usernameTaken });
          }
        },
      },
    );
  });

  return (
    <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-6">
      <PhotoPicker initialPhotoUrl={profile.photo_url} name={firstName || profile.username} />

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
            labelAside={<span className="type-label-s text-fg-subtle">{content.optional}</span>}
            autoComplete="family-name"
            error={errors.lastName?.message}
            {...form.register("lastName")}
          />
        </div>
        <p className="field-hint">{content.nameHint}</p>
      </div>

      <Controller
        control={form.control}
        name="username"
        render={({ field }) => (
          <UsernameField
            name={field.name}
            value={field.value}
            onChange={field.onChange}
            onBlur={field.onBlur}
            currentUsername={profile.username}
            error={errors.username?.message}
          />
        )}
      />

      <TextareaField
        label={content.bioLabel}
        placeholder={content.bioPlaceholder}
        maxLength={BIO_MAX_LENGTH}
        labelAside={
          <span className="type-label-s text-fg-subtle tabular-nums">
            {content.characterCount(bio.length, BIO_MAX_LENGTH)}
          </span>
        }
        error={errors.bio?.message}
        {...form.register("bio")}
      />

      {updateUser.error && !isUsernameTaken && (
        <Notice tone="danger" icon={CircleAlert} role="alert">
          {getProfileErrorMessage(updateUser.error)}
        </Notice>
      )}
      {showSavedNotice && updateUser.isSuccess && !isDirty && (
        <Notice tone="positive" icon={CircleCheck} role="status">
          {content.saved}
        </Notice>
      )}

      <StepActions>
        <Button type="submit" variant="primary" size="lg" block isLoading={updateUser.isPending}>
          {updateUser.isPending ? submittingLabel : submitLabel}
          {!updateUser.isPending && <ArrowRight aria-hidden />}
        </Button>
      </StepActions>
    </form>
  );
}
