"use client";

import { ArrowLeft, ArrowRight, CircleAlert, ImagePlus, Plus, RefreshCw, X } from "lucide-react";
import type { Route } from "next";
import { useRouter } from "next/navigation";
import { useRef, useState } from "react";

import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { TagsInput } from "@filmxfund/shared/components/ui/tags-input";
import { TextareaField } from "@filmxfund/shared/components/ui/textarea-field";
import { cn } from "@filmxfund/shared/lib/utils";

import { MAX_ALT_TEXT_LENGTH, MAX_POST_ITEMS, MAX_POST_TAGS } from "../constants";
import { postsContent } from "../content";
import { useFinalizePost, useMediaUpload, type AddRejection, type UploadItem } from "../hooks";
import type { Category } from "../types";
import { normalizeTag } from "../upload/normalize-tag";

const content = postsContent.upload;

function rejectionMessage(rejected: AddRejection[]): string {
  if (rejected.length === 0) return "";
  if (rejected.some((item) => item.reason === "too_many")) return content.rejectedTooMany;
  const first = rejected[0];
  return first.reason === "too_large"
    ? content.rejectedTooLarge(first.name)
    : content.rejectedUnsupported(first.name);
}

/** A small overlay the hero and thumbnails share, shown while an item is uploading or failed. */
function MediaStatus({ item, onRetry }: { item: UploadItem; onRetry: () => void }) {
  if (item.status === "uploading") {
    const percent = Math.round(item.progress * 100);
    return (
      <div className="absolute inset-0 flex flex-col items-center justify-center gap-1.5 bg-black/55">
        <span className="type-label-s text-white">{percent}%</span>
        <div className="h-1 w-2/3 max-w-28 overflow-hidden rounded-full bg-white/25">
          <div className="h-full rounded-full bg-gold" style={{ width: `${percent}%` }} />
        </div>
      </div>
    );
  }
  if (item.status === "error") {
    return (
      <button
        type="button"
        onClick={onRetry}
        className="absolute inset-0 flex flex-col items-center justify-center gap-1 bg-black/65 text-white"
      >
        <RefreshCw aria-hidden className="size-5" />
        <span className="type-label-s">{content.retry}</span>
      </button>
    );
  }
  return null;
}

/** The small media preview used inside both the hero and each thumbnail. */
function Preview({ item, className }: { item: UploadItem; className?: string }) {
  if (item.kind === "video") {
    return <video src={item.previewUrl} muted playsInline className={className} />;
  }
  // eslint-disable-next-line @next/next/no-img-element
  return <img src={item.previewUrl} alt="" className={className} />;
}

interface ThumbnailProps {
  item: UploadItem;
  index: number;
  isActive: boolean;
  onSelect: () => void;
  onRetry: () => void;
  onDragStart: () => void;
  onDragOver: (event: React.DragEvent) => void;
  onDrop: () => void;
}

function Thumbnail({
  item,
  index,
  isActive,
  onSelect,
  onRetry,
  onDragStart,
  onDragOver,
  onDrop,
}: ThumbnailProps) {
  return (
    <button
      type="button"
      draggable
      onClick={onSelect}
      onDragStart={onDragStart}
      onDragOver={onDragOver}
      onDrop={onDrop}
      aria-pressed={isActive}
      aria-label={`${item.kind === "video" ? "Video" : "Photo"} ${index + 1}`}
      className={cn(
        "relative aspect-square w-16 shrink-0 cursor-grab overflow-hidden rounded-md border bg-sunken active:cursor-grabbing",
        isActive ? "border-gold ring-1 ring-gold" : "border-line",
      )}
    >
      <Preview item={item} className="pointer-events-none size-full object-cover" />
      {index === 0 && (
        <span className="absolute inset-x-0 bottom-0 bg-tint-gold py-px text-center type-label-s text-gold">
          {content.cover}
        </span>
      )}
      <MediaStatus item={item} onRetry={onRetry} />
    </button>
  );
}

export function UploadPost({ categories }: { categories: Category[] }) {
  const router = useRouter();
  const media = useMediaUpload();
  const finalize = useFinalizePost();

  const [caption, setCaption] = useState("");
  const [crafts, setCrafts] = useState<string[]>([]);
  const [tags, setTags] = useState<string[]>([]);
  const [localError, setLocalError] = useState("");
  const [activeId, setActiveId] = useState<string | null>(null);
  const [altOpenFor, setAltOpenFor] = useState<string | null>(null);
  const dragId = useRef<string | null>(null);
  const idempotencyKey = useRef(crypto.randomUUID()); // stable across retries → idempotent finalize

  const busy = finalize.isPending;
  const { items } = media;

  // The hero shows the selected item, falling back to the first if the selection
  // was removed or nothing is selected yet.
  const active = items.find((item) => item.id === activeId) ?? items[0] ?? null;
  const activeIndex = active ? items.findIndex((item) => item.id === active.id) : -1;
  const altOpen = Boolean(active) && altOpenFor === active?.id && active?.kind === "photo";

  function handlePick(fileList: FileList | null) {
    if (!fileList || fileList.length === 0) return;
    const before = items.length;
    setLocalError(rejectionMessage(media.addFiles(fileList)));
    if (before === 0) setActiveId(null); // let the fallback select the first new item
  }

  function toggleCraft(slug: string) {
    setCrafts((previous) =>
      previous.includes(slug) ? previous.filter((other) => other !== slug) : [...previous, slug],
    );
  }

  function handleDrop(targetIndex: number) {
    if (dragId.current) media.reorderItem(dragId.current, targetIndex);
    dragId.current = null;
  }

  function handleSubmit(event: React.FormEvent) {
    event.preventDefault();
    if (busy) return; // double-submit guard
    if (items.length === 0) {
      setLocalError(content.noMedia);
      return;
    }
    if (!media.canFinalize) {
      setLocalError(content.waitForUploads);
      return;
    }
    setLocalError("");
    const payload = items.map((item) => ({
      uploadId: item.uploadId ?? "",
      altText: item.altText,
    }));
    finalize.mutate(
      { items: payload, caption, crafts, tags, idempotencyKey: idempotencyKey.current },
      { onSuccess: (post) => router.push(`/post/${post.id}` as Route) },
    );
  }

  const submitLabel = busy
    ? content.finalizing
    : media.isUploading
      ? content.uploading
      : content.submit;

  return (
    <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-6">
      <header className="flex flex-col gap-1">
        <h1 className="type-h3 text-fg">{content.title}</h1>
        <p className="type-body-s text-fg-muted">{content.subtitle}</p>
      </header>

      <div className="flex flex-col gap-3">
        <div className="flex items-baseline justify-between">
          <span className="type-overline text-fg-muted">{content.mediaLabel}</span>
          {items.length > 0 && (
            <span className="type-label-s text-fg-subtle">
              {content.counter(items.length, MAX_POST_ITEMS)}
            </span>
          )}
        </div>

        {active ? (
          <>
            {/* Hero preview — fixed height; letterboxes mixed aspect ratios. */}
            <div className="relative aspect-[4/5] max-h-[58vh] overflow-hidden rounded-lg border border-line bg-sunken">
              <Preview item={active} className="size-full object-contain" />

              <span className="absolute top-2 left-2 rounded bg-black/60 px-1.5 py-0.5 type-label-s text-white">
                {active.kind === "video" ? "VIDEO" : "PHOTO"}
              </span>

              <div className="absolute top-2 right-2 flex gap-1.5">
                {active.kind === "photo" && (
                  <button
                    type="button"
                    onClick={() => setAltOpenFor((open) => (open === active.id ? null : active.id))}
                    aria-expanded={altOpen}
                    className={cn(
                      "rounded-full px-2.5 py-1 type-label-s",
                      active.altText ? "bg-gold text-black" : "bg-black/60 text-white",
                    )}
                  >
                    {active.altText ? content.altChipSet : content.altChip}
                  </button>
                )}
                <button
                  type="button"
                  onClick={() => media.removeItem(active.id)}
                  aria-label={content.remove}
                  className="grid size-7 place-items-center rounded-full bg-black/60 text-white"
                >
                  <X aria-hidden className="size-4" />
                </button>
              </div>

              {activeIndex === 0 && (
                <span className="absolute bottom-2 left-2 rounded bg-tint-gold px-1.5 py-0.5 type-label-s text-gold">
                  {content.cover}
                </span>
              )}

              {/* Arrow fallback for reordering without a pointer drag. */}
              {items.length > 1 && (
                <div className="absolute inset-x-0 bottom-2 flex justify-center gap-2">
                  <button
                    type="button"
                    onClick={() => media.moveItem(active.id, -1)}
                    disabled={activeIndex === 0}
                    aria-label={content.moveEarlier}
                    className="grid size-8 place-items-center rounded-full bg-black/60 text-white disabled:opacity-40"
                  >
                    <ArrowLeft aria-hidden className="size-4" />
                  </button>
                  <button
                    type="button"
                    onClick={() => media.moveItem(active.id, 1)}
                    disabled={activeIndex === items.length - 1}
                    aria-label={content.moveLater}
                    className="grid size-8 place-items-center rounded-full bg-black/60 text-white disabled:opacity-40"
                  >
                    <ArrowRight aria-hidden className="size-4" />
                  </button>
                </div>
              )}

              <MediaStatus item={active} onRetry={() => media.retryItem(active.id)} />
            </div>

            {/* Alt-text editor — optional, only for the active photo. */}
            {altOpen && (
              <div className="flex flex-col gap-1.5 rounded-md border border-line bg-surface p-3">
                <TextareaField
                  label={content.altLabel}
                  placeholder={content.altPlaceholder}
                  value={active.altText}
                  onChange={(event) => media.setAltText(active.id, event.target.value)}
                  maxLength={MAX_ALT_TEXT_LENGTH}
                  rows={2}
                />
                <button
                  type="button"
                  onClick={() => setAltOpenFor(null)}
                  className="self-end type-label-s text-gold"
                >
                  {content.altDone}
                </button>
              </div>
            )}

            {/* Thumbnail strip — scrolls sideways, so the composer height never grows. */}
            <div
              className="flex gap-2 overflow-x-auto pb-1"
              role="listbox"
              aria-label={content.mediaLabel}
            >
              {items.map((item, index) => (
                <Thumbnail
                  key={item.id}
                  item={item}
                  index={index}
                  isActive={item.id === active.id}
                  onSelect={() => setActiveId(item.id)}
                  onRetry={() => media.retryItem(item.id)}
                  onDragStart={() => (dragId.current = item.id)}
                  onDragOver={(event) => event.preventDefault()}
                  onDrop={() => handleDrop(index)}
                />
              ))}

              {items.length < MAX_POST_ITEMS && (
                <label className="grid aspect-square w-16 shrink-0 cursor-pointer place-items-center rounded-md border border-dashed border-line-strong bg-surface text-fg-muted transition-colors hover:border-gold hover:text-gold">
                  <Plus aria-hidden className="size-5" />
                  <span className="sr-only">{content.addMore}</span>
                  <input
                    type="file"
                    accept="image/*,video/*"
                    multiple
                    className="sr-only"
                    onChange={(event) => {
                      handlePick(event.target.files);
                      event.target.value = ""; // allow re-picking the same file
                    }}
                  />
                </label>
              )}
            </div>
            <p className="type-label-s text-fg-subtle">{content.reorderHint}</p>
          </>
        ) : (
          /* Empty state — one large picker. */
          <label className="flex aspect-[4/5] max-h-[58vh] cursor-pointer flex-col items-center justify-center gap-3 rounded-lg border border-dashed border-line-strong bg-surface text-center transition-colors hover:border-gold">
            <ImagePlus aria-hidden className="size-8 text-fg-muted" />
            <span className="type-label text-fg">{content.pickMedia}</span>
            <span className="type-label-s text-fg-subtle">{content.pickMediaHint}</span>
            <input
              type="file"
              accept="image/*,video/*"
              multiple
              className="sr-only"
              onChange={(event) => {
                handlePick(event.target.files);
                event.target.value = "";
              }}
            />
          </label>
        )}

        <p className="type-label-s text-fg-subtle">{content.helper}</p>
      </div>

      <TextareaField
        label={content.captionLabel}
        placeholder={content.captionPlaceholder}
        value={caption}
        onChange={(event) => setCaption(event.target.value)}
        disabled={busy}
      />

      <fieldset className="flex flex-col gap-2" disabled={busy}>
        <legend className="type-overline text-fg-muted">{content.craftsLabel}</legend>
        <p className="type-label-s text-fg-subtle">{content.craftsHint}</p>
        <div className="mt-1 flex flex-wrap gap-2">
          {categories.map((category) => {
            const selected = crafts.includes(category.slug);
            return (
              <button
                key={category.slug}
                type="button"
                aria-pressed={selected}
                onClick={() => toggleCraft(category.slug)}
                className={cn(
                  "rounded-md border px-3 py-1.5 type-label-s transition-colors disabled:opacity-60",
                  selected
                    ? "border-gold bg-tint-gold text-fg"
                    : "border-line bg-surface text-fg-muted hover:border-line-strong",
                )}
              >
                {category.name}
              </button>
            );
          })}
        </div>
      </fieldset>

      <TagsInput
        value={tags}
        onChange={setTags}
        normalize={normalizeTag}
        max={MAX_POST_TAGS}
        label={content.topicsLabel}
        hint={content.topicsHint}
        placeholder={content.topicsPlaceholder}
        removeLabel={content.topicsRemove}
        disabled={busy}
      />

      {(localError || finalize.isError) && (
        <Notice tone="danger" icon={CircleAlert} role="alert">
          {localError || content.failed}
        </Notice>
      )}

      <Button type="submit" variant="primary" size="lg" block isLoading={busy || media.isUploading}>
        {submitLabel}
      </Button>
    </form>
  );
}
