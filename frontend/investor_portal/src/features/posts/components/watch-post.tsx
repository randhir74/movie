"use client";

import { BadgeCheck, CircleAlert, Loader2 } from "lucide-react";

import { Badge } from "@filmxfund/shared/components/ui/badge";
import { Notice } from "@filmxfund/shared/components/ui/notice";

import { postsContent } from "../content";
import { usePost } from "../hooks";
import type { Post } from "../types";

const content = postsContent.watch;

/** The watch view: video player (or a processing/failed state), author, caption. */
export function WatchPost({ initialPost }: { initialPost: Post }) {
  const { data: post } = usePost(initialPost.id, initialPost);
  const { author } = post;

  return (
    <article className="flex flex-col gap-4">
      <Media post={post} />

      <div className="flex items-center gap-3">
        {author.photo_url ? (
          // eslint-disable-next-line @next/next/no-img-element
          <img
            src={author.photo_url}
            alt=""
            className="size-10 rounded-full border border-line object-cover"
          />
        ) : (
          <span className="grid size-10 place-items-center rounded-full border border-line bg-surface type-label text-fg-muted">
            {(author.name || author.username || "?").charAt(0).toUpperCase()}
          </span>
        )}
        <div className="flex flex-col">
          <span className="flex items-center gap-1 type-label text-fg">
            {author.name || `@${author.username}`}
            {author.is_verified && <BadgeCheck aria-hidden className="size-4 text-gold" />}
          </span>
          {author.open_to_opportunities && (
            <span className="type-label-s text-gold">{content.openToOpportunities}</span>
          )}
        </div>
      </div>

      {post.caption && <p className="type-body text-fg">{post.caption}</p>}

      {post.crafts.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {post.crafts.map((craft) => (
            <Badge key={craft.slug}>{craft.name}</Badge>
          ))}
        </div>
      )}
    </article>
  );
}

/** The video once ready, or a processing / failed placeholder while it is not. */
function Media({ post }: { post: Post }) {
  if (post.processing_status === "READY") {
    return (
      <video
        controls
        playsInline
        poster={post.thumbnail_url || undefined}
        className="aspect-video w-full rounded-lg border border-line bg-sunken"
      >
        <source src={post.media_url} />
      </video>
    );
  }

  if (post.processing_status === "FAILED") {
    return (
      <Notice tone="danger" icon={CircleAlert} role="alert">
        {content.failed}
      </Notice>
    );
  }

  return (
    <div className="relative flex aspect-video w-full flex-col items-center justify-center gap-2 overflow-hidden rounded-lg border border-line bg-sunken text-center">
      {post.thumbnail_url && (
        // eslint-disable-next-line @next/next/no-img-element
        <img src={post.thumbnail_url} alt="" className="absolute inset-0 size-full object-cover opacity-30" />
      )}
      <Loader2 aria-hidden className="relative size-6 animate-spin text-gold" />
      <p className="relative type-label text-fg">{content.processing}</p>
      <p className="relative type-label-s text-fg-subtle">{content.processingHint}</p>
    </div>
  );
}
