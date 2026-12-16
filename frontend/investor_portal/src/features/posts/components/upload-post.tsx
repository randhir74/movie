"use client";

import { CircleAlert, UploadCloud } from "lucide-react";
import type { Route } from "next";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { TextareaField } from "@filmxfund/shared/components/ui/textarea-field";
import { cn } from "@filmxfund/shared/lib/utils";

import { postsContent } from "../content";
import { useCreatePost } from "../hooks";
import type { Category } from "../types";

const content = postsContent.upload;

export function UploadPost({ categories }: { categories: Category[] }) {
  const router = useRouter();
  const createPost = useCreatePost();

  const [video, setVideo] = useState<File | null>(null);
  const [previewUrl, setPreviewUrl] = useState("");
  const [caption, setCaption] = useState("");
  const [crafts, setCrafts] = useState<string[]>([]);
  const [localError, setLocalError] = useState("");

  // Clean up the object URL so a back/forward or re-pick never leaks it.
  useEffect(() => {
    return () => {
      if (previewUrl) URL.revokeObjectURL(previewUrl);
    };
  }, [previewUrl]);

  function pickVideo(file: File | undefined) {
    if (!file) return;
    setVideo(file);
    setPreviewUrl((previous) => {
      if (previous) URL.revokeObjectURL(previous);
      return URL.createObjectURL(file);
    });
    setLocalError("");
  }

  function toggleCraft(slug: string) {
    setCrafts((previous) =>
      previous.includes(slug) ? previous.filter((s) => s !== slug) : [...previous, slug],
    );
  }

  function handleSubmit(event: React.FormEvent) {
    event.preventDefault();
    if (!video) {
      setLocalError(content.noVideo);
      return;
    }
    createPost.mutate(
      { video, caption, crafts },
      { onSuccess: (post) => router.push(`/post/${post.id}` as Route) },
    );
  }

  return (
    <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-6">
      <header className="flex flex-col gap-1">
        <h1 className="type-h3 text-fg">{content.title}</h1>
        <p className="type-body-s text-fg-muted">{content.subtitle}</p>
      </header>

      {previewUrl ? (
        <div className="flex flex-col gap-2">
          <video
            src={previewUrl}
            controls
            playsInline
            className="aspect-video w-full rounded-lg border border-line bg-sunken"
          />
          <label className="self-start">
            <span className="link cursor-pointer type-label-s">{content.changeVideo}</span>
            <input
              type="file"
              accept="video/*"
              className="sr-only"
              onChange={(e) => pickVideo(e.target.files?.[0])}
            />
          </label>
        </div>
      ) : (
        <label className="flex cursor-pointer flex-col items-center justify-center gap-2 rounded-lg border border-dashed border-line-strong bg-surface p-10 text-center transition-colors hover:border-gold">
          <UploadCloud aria-hidden className="size-6 text-fg-muted" />
          <span className="type-label text-fg">{content.pickVideo}</span>
          <span className="type-label-s text-fg-subtle">MP4, MOV or WebM</span>
          <input
            type="file"
            accept="video/*"
            className="sr-only"
            onChange={(e) => pickVideo(e.target.files?.[0])}
          />
        </label>
      )}

      <TextareaField
        label={content.captionLabel}
        placeholder={content.captionPlaceholder}
        value={caption}
        onChange={(e) => setCaption(e.target.value)}
      />

      <fieldset className="flex flex-col gap-2">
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
                  "rounded-md border px-3 py-1.5 type-label-s transition-colors",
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

      {(localError || createPost.error) && (
        <Notice tone="danger" icon={CircleAlert} role="alert">
          {localError || content.failed}
        </Notice>
      )}

      <Button type="submit" variant="primary" size="lg" block isLoading={createPost.isPending}>
        {createPost.isPending ? content.submitting : content.submit}
      </Button>
    </form>
  );
}
