"use client";

import { zodResolver } from "@hookform/resolvers/zod";
import { CircleAlert } from "lucide-react";
import { useForm } from "react-hook-form";

import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { HTTP_STATUS } from "@filmxfund/shared/features/auth/errors";

import { MAX_WORK_LINKS } from "../constants";
import { profileContent } from "../content";
import { getProfileErrorMessage } from "../errors";
import { useAddWorkLink, useRemoveWorkLink, useUpdateWorkLink } from "../hooks";
import { workLinkSchema, type WorkLinkInput, type WorkLinkOutput } from "../schemas";
import type { WorkLink } from "../types";
import { WorkLinkFields } from "./work-link-fields";
import { LinkListHeader } from "./link-list-header";
import { AddLinkButton } from "./add-link-button";

const content = profileContent.work;

/** Messages for the statuses the link endpoints use. */
const linkErrorMessages = {
  [HTTP_STATUS.conflict]: profileContent.errors.notEditable,
};

export interface WorkLinksEditorProps {
  workLinks: WorkLink[];
}

/** Edit profile: change, remove and add work links, one card at a time. */
export function WorkLinksEditor({ workLinks }: WorkLinksEditorProps) {
  return (
    <section className="flex flex-col gap-3">
      <LinkListHeader
        title={content.workTitle}
        count={content.linkCount(workLinks.length, MAX_WORK_LINKS)}
      />
      {workLinks.map((workLink, index) => (
        <ExistingWorkLinkCard key={workLink.id} workLink={workLink} position={index + 1} />
      ))}
      {workLinks.length < MAX_WORK_LINKS && <NewWorkLinkCard position={workLinks.length + 1} />}
      <p className="field-hint">{content.workHint}</p>
    </section>
  );
}

function ExistingWorkLinkCard({ workLink, position }: { workLink: WorkLink; position: number }) {
  const updateLink = useUpdateWorkLink();
  const removeLink = useRemoveWorkLink();
  const form = useForm<WorkLinkInput, unknown, WorkLinkOutput>({
    resolver: zodResolver(workLinkSchema),
    defaultValues: { url: workLink.url, title: workLink.title },
  });
  const { errors, isDirty } = form.formState;
  const error = updateLink.error ?? removeLink.error;

  return (
    <form
      noValidate
      onSubmit={form.handleSubmit((values) => updateLink.mutate({ id: workLink.id, body: values }))}
    >
      <WorkLinkFields
        heading={content.workLinkLabel(position)}
        urlProps={form.register("url")}
        urlError={errors.url?.message}
        titleProps={form.register("title")}
        titleError={errors.title?.message}
        actions={
          <>
            {error && (
              <Notice tone="danger" icon={CircleAlert} role="alert">
                {getProfileErrorMessage(error, {
                  ...linkErrorMessages,
                  [HTTP_STATUS.unprocessableEntity]: removeLink.error
                    ? profileContent.errors.lastLink
                    : profileContent.errors.invalid,
                })}
              </Notice>
            )}
            <div className="flex justify-end gap-2">
              <Button
                variant="ghost"
                size="sm"
                isLoading={removeLink.isPending}
                onClick={() => removeLink.mutate(workLink.id)}
              >
                {content.remove}
              </Button>
              {isDirty && (
                <Button
                  type="submit"
                  variant="secondary"
                  size="sm"
                  isLoading={updateLink.isPending}
                >
                  {content.save}
                </Button>
              )}
            </div>
          </>
        }
      />
    </form>
  );
}

function NewWorkLinkCard({ position }: { position: number }) {
  const addLink = useAddWorkLink();
  const emptyValues = { url: "", title: "" };
  const form = useForm<WorkLinkInput, unknown, WorkLinkOutput>({
    resolver: zodResolver(workLinkSchema),
    defaultValues: emptyValues,
  });
  const { errors } = form.formState;

  return (
    <form
      noValidate
      onSubmit={form.handleSubmit((values) =>
        addLink.mutate(values, { onSuccess: () => form.reset(emptyValues) }),
      )}
    >
      <WorkLinkFields
        heading={content.workLinkLabel(position)}
        urlProps={form.register("url")}
        urlError={errors.url?.message}
        titleProps={form.register("title")}
        titleError={errors.title?.message}
        actions={
          <>
            {addLink.error && (
              <Notice tone="danger" icon={CircleAlert} role="alert">
                {getProfileErrorMessage(addLink.error, linkErrorMessages)}
              </Notice>
            )}
            <AddLinkButton
              label={addLink.isPending ? profileContent.setup.saving : content.addWorkLink}
            />
          </>
        }
      />
    </form>
  );
}
