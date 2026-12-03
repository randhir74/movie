"use client";

import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import type { ReactNode } from "react";

import { buttonVariants } from "@filmxfund/shared/components/ui/button";
import { routes } from "@filmxfund/shared/config/routes";

import { profileContent } from "../content";
import { useProfile } from "../hooks";
import type { Category, Profile } from "../types";
import { AboutYouForm } from "./about-you-form";
import { CraftEditor } from "./craft-editor";
import { SectionHeader } from "./section-header";
import { SocialProfilesEditor } from "./social-profiles-editor";
import { StatusBanner } from "./status-banner";
import { WorkLinksEditor } from "./work-links-editor";

const content = profileContent.edit;

export interface EditProfileProps {
  initialProfile: Profile;
  categories: Category[];
}

/** Edit profile: details, categories and links, each saved on its own. */
export function EditProfile({ initialProfile, categories }: EditProfileProps) {
  const { data: profile } = useProfile(initialProfile);
  const { creator } = profile;

  return (
    <div className="flex flex-col gap-10">
      <div className="flex flex-col items-start gap-4">
        <Link
          href={routes.profile}
          className={buttonVariants({ variant: "ghost", size: "sm", className: "-ml-3" })}
        >
          <ArrowLeft aria-hidden />
          {content.backToProfile}
        </Link>
        <h1 className="type-h1 text-fg">{content.title}</h1>
      </div>

      {creator && <StatusBanner creator={creator} />}

      <EditSection title={content.aboutYouTitle}>
        <AboutYouForm
          profile={profile}
          submitLabel={profileContent.aboutYou.save}
          submittingLabel={profileContent.setup.saving}
          showSavedNotice
        />
      </EditSection>

      {creator && (
        <>
          <EditSection title={content.craftTitle}>
            <CraftEditor
              categories={categories}
              initialSelected={creator.categories.map((category) => category.slug)}
            />
          </EditSection>

          <EditSection title={content.linksTitle}>
            <div className="flex flex-col gap-8">
              <SocialProfilesEditor socialProfiles={creator.social_profiles} />
              <WorkLinksEditor workLinks={creator.work_links} />
            </div>
          </EditSection>
        </>
      )}
    </div>
  );
}

function EditSection({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-6">
      <SectionHeader title={title} />
      {children}
    </section>
  );
}
