"use client";

import { CircleAlert, CircleCheck } from "lucide-react";
import { useState } from "react";

import { Button } from "@filmxfund/shared/components/ui/button";
import { Notice } from "@filmxfund/shared/components/ui/notice";
import { HTTP_STATUS } from "@filmxfund/shared/features/auth/errors";

import { profileContent } from "../content";
import { getProfileErrorMessage } from "../errors";
import { useUpdateCategories } from "../hooks";
import { categoriesSchema } from "../schemas";
import type { Category } from "../types";
import { CategoryPicker } from "./category-picker";

const content = profileContent.craft;

export interface CraftEditorProps {
  categories: Category[];
  initialSelected: string[];
}

/** Edit profile: change the creator's categories. */
export function CraftEditor({ categories, initialSelected }: CraftEditorProps) {
  const updateCategories = useUpdateCategories();
  const [selected, setSelected] = useState(initialSelected);
  const [validationError, setValidationError] = useState<string>();

  const handleSave = () => {
    const result = categoriesSchema.safeParse(selected);
    if (!result.success) {
      setValidationError(result.error.issues[0]?.message);
      return;
    }
    updateCategories.mutate(selected);
  };

  return (
    <div className="flex flex-col gap-6">
      <CategoryPicker
        categories={categories}
        selected={selected}
        onChange={(next) => {
          setSelected(next);
          setValidationError(undefined);
          updateCategories.reset();
        }}
        error={validationError}
      />
      {updateCategories.error && (
        <Notice tone="danger" icon={CircleAlert} role="alert">
          {getProfileErrorMessage(updateCategories.error, {
            [HTTP_STATUS.conflict]: profileContent.errors.notEditable,
          })}
        </Notice>
      )}
      {updateCategories.isSuccess && (
        <Notice tone="positive" icon={CircleCheck} role="status">
          {content.saved}
        </Notice>
      )}
      <Button
        variant="primary"
        size="lg"
        block
        onClick={handleSave}
        isLoading={updateCategories.isPending}
      >
        {content.save}
      </Button>
    </div>
  );
}
