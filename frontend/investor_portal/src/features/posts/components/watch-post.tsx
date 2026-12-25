"use client";

import { BadgeCheck } from "lucide-react";

import { Badge } from "@filmxfund/shared/components/ui/badge";

import { postsContent } from "../content";
import { usePost } from "../hooks";
import type { Post } from "../types";
import { PostGallery } from "./post-gallery";

const content = postsContent.watch;

/** The watch view: the media gallery (carousel), author, caption and crafts. */
export function WatchPost({ initialPost }: { initialPost: Post }) {
  const { data: post } = usePost(initialPost.id, initialPost);
  const { author } = post;

  return (
    <article className="flex flex-col gap-4">
      <PostGallery media={post.media} />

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

      {post.tags.length > 0 && (
        <div className="flex flex-wrap gap-x-3 gap-y-1">
          {post.tags.map((tag) => (
            <span key={tag} className="type-label-s text-fg-subtle">
              #{tag}
            </span>
          ))}
        </div>
      )}
    </article>
  );
}
