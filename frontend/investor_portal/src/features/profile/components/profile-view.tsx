import { ExternalLink, LockKeyhole, Pencil, Play } from "lucide-react";
import Image from "next/image";
import Link from "next/link";

import { buttonVariants } from "@filmxfund/shared/components/ui/button";
import { routes } from "@filmxfund/shared/config/routes";
import { cn } from "@filmxfund/shared/lib/utils";

import { socialPlatformLabel } from "../constants";
import { profileContent } from "../content";
import type { Creator, Profile, WorkLink } from "../types";
import { Avatar } from "./avatar";
import { SocialIcon } from "./social-icon";
import { StatusBanner } from "./status-banner";

const content = profileContent.profile;

export interface ProfileViewProps {
  profile: Profile;
}

/** The signed-in creator's own profile page (Stitch: "My profile (Under Review)"). */
export function ProfileView({ profile }: ProfileViewProps) {
  const { creator } = profile;
  const fullName = [profile.first_name, profile.last_name].filter(Boolean).join(" ");

  return (
    <div className="flex flex-col gap-6">
      {creator && <StatusBanner creator={creator} />}

      <section className="flex flex-col items-center gap-4 text-center">
        <Avatar photoUrl={profile.photo_url} name={fullName} className="size-24 border-0" />
        <div className="flex flex-col items-center gap-1">
          <h1 className="type-h2 text-fg">{fullName}</h1>
          <p className="type-label text-fg-muted">@{profile.username}</p>
          {creator && <StatusPill creator={creator} />}
        </div>

        {creator && creator.categories.length > 0 && (
          <ul className="flex flex-wrap justify-center gap-2">
            {creator.categories.map((category) => (
              <li
                key={category.slug}
                className="rounded-full bg-surface px-3.5 py-1.5 type-label text-fg"
              >
                {category.name}
              </li>
            ))}
          </ul>
        )}

        {profile.bio && <p className="type-body text-fg-muted">{profile.bio}</p>}

        {creator && creator.social_profiles.length > 0 && (
          <ul className="flex flex-wrap justify-center gap-3">
            {creator.social_profiles.map((socialProfile) => (
              <li key={socialProfile.id}>
                <a
                  href={socialProfile.url}
                  target="_blank"
                  rel="noopener noreferrer"
                  aria-label={content.openLink(socialPlatformLabel(socialProfile.platform))}
                  className="grid size-10 place-items-center rounded-md bg-surface text-fg transition-colors hover:text-gold"
                >
                  <SocialIcon platform={socialProfile.platform} className="size-5" />
                </a>
              </li>
            ))}
          </ul>
        )}
      </section>

      <Link href={routes.editProfile} className={buttonVariants({ variant: "tonal", block: true })}>
        <Pencil aria-hidden className="text-fg-muted" />
        {content.editProfile}
      </Link>

      {creator && <BestWork creator={creator} />}
    </div>
  );
}

/** "• UNDER REVIEW" in gold, with a pulsing dot while the application waits. */
function StatusPill({ creator }: { creator: Creator }) {
  const isUnderReview = creator.status === "SUBMITTED";
  return (
    <span className="mt-2 inline-flex items-center gap-1.5 rounded-full bg-tint-gold px-3 py-1 type-overline text-gold">
      <span
        aria-hidden
        className={cn("size-1.5 rounded-full bg-gold", isUnderReview && "animate-pulse")}
      />
      {profileContent.statusBadge[creator.status]}
    </span>
  );
}

function BestWork({ creator }: { creator: Creator }) {
  const isApproved = creator.status === "APPROVED";
  return (
    <section className="flex flex-col gap-3 pt-4">
      <div className="flex items-center justify-between gap-4">
        <h2 className="type-h3 text-fg">{content.bestWork}</h2>
        <span className="type-overline text-fg-muted">
          {content.bestWorkCount(creator.work_links.length)}
        </span>
      </div>
      {creator.work_links.length === 0 ? (
        <p className="type-body-s text-fg-subtle">{content.noWorkLinks}</p>
      ) : (
        <ul className="flex flex-col gap-4">
          {creator.work_links.map((workLink) => (
            <li key={workLink.id}>
              <WorkLinkCard workLink={workLink} />
            </li>
          ))}
        </ul>
      )}
      <footer className="flex flex-col items-center gap-1 pt-6 text-center">
        {!isApproved && (
          <span className="inline-flex items-center gap-1.5 type-overline text-fg-subtle">
            <LockKeyhole aria-hidden className="size-4" />
            {content.showcaseLocked}
          </span>
        )}
        <p className="max-w-xs type-body-s text-fg-muted">
          {isApproved ? content.approvedEmptyState : content.pendingEmptyState}
        </p>
      </footer>
    </section>
  );
}

/** A work link as a 16:9 card: thumbnail, source badge and play mark, then title and site. */
function WorkLinkCard({ workLink }: { workLink: WorkLink }) {
  const host = new URL(workLink.url).hostname.replace(/^www\./, "");
  const source = host.split(".")[0];
  return (
    <a
      href={workLink.url}
      target="_blank"
      rel="noopener noreferrer"
      className="group flex flex-col overflow-hidden rounded-lg bg-surface"
    >
      <div className="relative aspect-video overflow-hidden bg-sunken">
        {workLink.thumbnail_url && (
          // YouTube's image host; Next's optimizer isn't set up for it.
          <Image
            src={workLink.thumbnail_url}
            alt=""
            fill
            sizes="(min-width: 640px) 500px, 100vw"
            unoptimized
            className="object-cover transition-transform duration-500 group-hover:scale-105"
          />
        )}
        <div
          aria-hidden
          className="absolute inset-0 bg-linear-to-t from-surface via-canvas/40 to-transparent"
        />
        <span className="absolute top-2.5 left-2.5 rounded-sm bg-sunken/80 px-2 py-0.5 type-overline text-fg backdrop-blur">
          {source}
        </span>
        <span className="absolute inset-0 grid place-items-center">
          <span className="grid size-11 place-items-center rounded-full bg-sunken/70 text-gold backdrop-blur transition-colors group-hover:bg-gold group-hover:text-on-gold">
            <Play aria-hidden className="size-5 fill-current" />
          </span>
        </span>
      </div>
      <div className="flex items-center justify-between gap-3 p-4">
        <div className="flex min-w-0 flex-col gap-0.5">
          <span className="truncate type-body-l font-medium text-fg">{workLink.title || host}</span>
          <span className="type-body-s text-fg-muted">{host}</span>
        </div>
        <ExternalLink
          aria-hidden
          className="size-5 shrink-0 text-fg-muted transition-colors group-hover:text-gold"
        />
      </div>
    </a>
  );
}
