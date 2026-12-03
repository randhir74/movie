import { CircleAlert, Clock } from "lucide-react";

import { cn } from "@filmxfund/shared/lib/utils";

import { profileContent } from "../content";
import type { Creator } from "../types";

const banners = profileContent.statusBanner;

type BannerStatus = keyof typeof banners;

function hasBanner(status: string): status is BannerStatus {
  return status in banners;
}

export interface StatusBannerProps {
  creator: Creator;
}

/** Tells the creator where their application stands, with the team's note if there is one. */
export function StatusBanner({ creator }: StatusBannerProps) {
  if (!hasBanner(creator.status)) return null;
  const banner = banners[creator.status];
  const isUnderReview = creator.status === "SUBMITTED";
  const Icon = isUnderReview ? Clock : CircleAlert;

  return (
    <section
      role="status"
      className={cn(
        "flex items-start gap-3 rounded-lg p-4",
        isUnderReview ? "bg-tint-info" : "bg-tint-danger",
      )}
    >
      <span className="grid size-9 shrink-0 place-items-center rounded-md bg-surface">
        <Icon
          aria-hidden
          className={cn("size-5", isUnderReview ? "text-gold" : "text-danger-fg")}
        />
      </span>
      <div className="flex min-w-0 flex-col gap-1">
        <h2 className="type-h3 text-fg">{banner.title}</h2>
        <p className="type-body-s text-fg-muted">{banner.description}</p>
        {creator.review_note && <p className="mt-1 type-body-s text-fg">{creator.review_note}</p>}
      </div>
    </section>
  );
}
