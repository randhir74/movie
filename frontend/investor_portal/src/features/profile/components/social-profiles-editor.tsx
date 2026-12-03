"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { CircleAlert } from "lucide-react";
import { useForm } from "react-hook-form";

import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { HTTP_STATUS } from "@filmxfund/shared/features/auth/errors";

import { DEFAULT_SOCIAL_PLATFORM, MAX_SOCIAL_PROFILES } from "../constants";
import { profileContent } from "../content";
import { getProfileErrorMessage } from "../errors";
import { useAddSocialProfile, useRemoveSocialProfile, useUpdateSocialProfile } from "../hooks";
import { socialProfileSchema, type SocialProfileInput, type SocialProfileOutput } from "../schemas";
import type { SocialProfile } from "../types";
import { SocialProfileFields } from "./social-profile-fields";
import { LinkListHeader } from "./link-list-header";
import { AddLinkButton } from "./add-link-button";

const content = profileContent.work;

/** Messages for the statuses the link endpoints use. */
const linkErrorMessages = {
  [HTTP_STATUS.conflict]: profileContent.errors.notEditable,
};

export interface SocialProfilesEditorProps {
  socialProfiles: SocialProfile[];
}

/** Edit profile: change, remove and add social profiles, one row at a time. */
export function SocialProfilesEditor({ socialProfiles }: SocialProfilesEditorProps) {
  return (
    <section className="flex flex-col gap-3">
      <LinkListHeader
        title={content.socialTitle}
        count={content.addedCount(socialProfiles.length)}
      />
      {socialProfiles.map((socialProfile) => (
        <ExistingSocialProfileRow key={socialProfile.id} socialProfile={socialProfile} />
      ))}
      {socialProfiles.length < MAX_SOCIAL_PROFILES && <NewSocialProfileRow />}
      <p className="field-hint">{content.socialHint}</p>
    </section>
  );
}

function ExistingSocialProfileRow({ socialProfile }: { socialProfile: SocialProfile }) {
  const updateProfile = useUpdateSocialProfile();
  const removeProfile = useRemoveSocialProfile();
  const form = useForm<SocialProfileInput, unknown, SocialProfileOutput>({
    resolver: zodResolver(socialProfileSchema),
    defaultValues: { platform: socialProfile.platform, url: socialProfile.url },
  });
  const error = updateProfile.error ?? removeProfile.error;

  return (
    <form
      noValidate
      onSubmit={form.handleSubmit((values) =>
        updateProfile.mutate({ id: socialProfile.id, body: values }),
      )}
      className="flex flex-col gap-2"
    >
      <SocialProfileFields
        platformProps={form.register("platform")}
        urlProps={form.register("url")}
        urlError={form.formState.errors.url?.message}
      />
      {error && (
        <Notice tone="danger" icon={CircleAlert} role="alert">
          {getProfileErrorMessage(error, {
            ...linkErrorMessages,
            [HTTP_STATUS.unprocessableEntity]: removeProfile.error
              ? profileContent.errors.lastLink
              : profileContent.errors.invalid,
          })}
        </Notice>
      )}
      <div className="flex justify-end gap-2">
        <Button
          variant="ghost"
          size="sm"
          isLoading={removeProfile.isPending}
          onClick={() => removeProfile.mutate(socialProfile.id)}
        >
          {content.remove}
        </Button>
        {form.formState.isDirty && (
          <Button type="submit" variant="secondary" size="sm" isLoading={updateProfile.isPending}>
            {content.save}
          </Button>
        )}
      </div>
    </form>
  );
}

function NewSocialProfileRow() {
  const addProfile = useAddSocialProfile();
  const emptyValues = { platform: DEFAULT_SOCIAL_PLATFORM, url: "" };
  const form = useForm<SocialProfileInput, unknown, SocialProfileOutput>({
    resolver: zodResolver(socialProfileSchema),
    defaultValues: emptyValues,
  });

  return (
    <form
      noValidate
      onSubmit={form.handleSubmit((values) =>
        addProfile.mutate(values, { onSuccess: () => form.reset(emptyValues) }),
      )}
      className="flex flex-col gap-2"
    >
      <SocialProfileFields
        platformProps={form.register("platform")}
        urlProps={form.register("url")}
        urlError={form.formState.errors.url?.message}
      />
      {addProfile.error && (
        <Notice tone="danger" icon={CircleAlert} role="alert">
          {getProfileErrorMessage(addProfile.error, linkErrorMessages)}
        </Notice>
      )}
      <AddLinkButton
        label={addProfile.isPending ? profileContent.setup.saving : content.addProfile}
      />
    </form>
  );
}
