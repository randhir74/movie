"use client";

import { ChevronLeft, ChevronRight, CircleAlert, Loader2 } from "lucide-react";
import { useCallback, useEffect, useRef, useState } from "react";

import { Notice } from "@filmxfund/shared/components/ui/notice";
import { cn } from "@filmxfund/shared/lib/utils";

import { postsContent } from "../content";
import type { PostMediaItem } from "../types";

const content = postsContent.watch;

/** A single gallery slide: a playable video, a photo, or a per-item processing /
 * failed placeholder while a video isn't ready. */
function GalleryItem({ item }: { item: PostMediaItem }) {
  if (item.processing_status === "FAILED") {
    return (
      <div className="grid size-full place-items-center p-6">
        <Notice tone="danger" icon={CircleAlert} role="alert">
          {content.failed}
        </Notice>
      </div>
    );
  }
  if (item.processing_status !== "READY") {
    return (
      <div className="flex size-full flex-col items-center justify-center gap-2 text-center">
        <Loader2 aria-hidden className="size-6 animate-spin text-gold" />
        <p className="type-label-s text-fg-muted">{content.processing}</p>
      </div>
    );
  }
  if (item.media_type === "VIDEO") {
    return (
      <video
        controls
        playsInline
        poster={item.thumbnail_url || undefined}
        className="size-full object-contain"
      >
        <source src={item.media_url} />
      </video>
    );
  }
  return (
    // eslint-disable-next-line @next/next/no-img-element
    <img src={item.media_url} alt={item.alt_text} className="size-full object-contain" />
  );
}

/**
 * A swipeable gallery of a post's media. One item renders as a single frame;
 * several render as a native scroll-snap carousel with Prev/Next buttons, left/
 * right arrow keys, a counter and dots. Mixed aspect ratios letterbox into one
 * frame (object-contain on black).
 */
export function PostGallery({ media }: { media: PostMediaItem[] }) {
  const trackRef = useRef<HTMLDivElement>(null);
  const [active, setActive] = useState(0);
  const hasMany = media.length > 1;

  const syncActive = useCallback(() => {
    const track = trackRef.current;
    if (!track || track.clientWidth === 0) return;
    setActive(Math.round(track.scrollLeft / track.clientWidth));
  }, []);

  const scrollToIndex = useCallback(
    (index: number) => {
      const track = trackRef.current;
      if (!track) return;
      const clamped = Math.max(0, Math.min(media.length - 1, index));
      track.scrollTo({ left: clamped * track.clientWidth, behavior: "smooth" });
    },
    [media.length],
  );

  useEffect(() => {
    if (!hasMany) return;
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "ArrowLeft") scrollToIndex(active - 1);
      if (event.key === "ArrowRight") scrollToIndex(active + 1);
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [active, hasMany, scrollToIndex]);

  if (media.length === 0) return null;

  return (
    <div className="flex flex-col gap-3">
      <div className="relative">
        <div
          ref={trackRef}
          onScroll={syncActive}
          className="flex snap-x snap-mandatory [scrollbar-width:none] overflow-x-auto rounded-lg border border-line bg-black [-ms-overflow-style:none]"
        >
          {media.map((item, index) => (
            <div key={index} className="aspect-[4/5] w-full min-w-0 shrink-0 snap-center">
              <GalleryItem item={item} />
            </div>
          ))}
        </div>

        {hasMany && (
          <>
            <button
              type="button"
              onClick={() => scrollToIndex(active - 1)}
              disabled={active === 0}
              aria-label={content.previous}
              className="absolute top-1/2 left-2 grid size-9 -translate-y-1/2 place-items-center rounded-full border border-white/20 bg-black/55 text-white disabled:opacity-30"
            >
              <ChevronLeft aria-hidden className="size-5" />
            </button>
            <button
              type="button"
              onClick={() => scrollToIndex(active + 1)}
              disabled={active === media.length - 1}
              aria-label={content.next}
              className="absolute top-1/2 right-2 grid size-9 -translate-y-1/2 place-items-center rounded-full border border-white/20 bg-black/55 text-white disabled:opacity-30"
            >
              <ChevronRight aria-hidden className="size-5" />
            </button>
            <span className="absolute top-2 right-2 rounded-full border border-white/15 bg-black/55 px-2.5 py-1 type-label-s text-white">
              {content.counter(active + 1, media.length)}
            </span>
          </>
        )}
      </div>

      {hasMany && (
        <div className="flex justify-center gap-2">
          {media.map((_, index) => (
            <span
              key={index}
              className={cn(
                "size-1.5 rounded-full",
                index === active ? "bg-gold" : "bg-line-strong",
              )}
            />
          ))}
        </div>
      )}
    </div>
  );
}
