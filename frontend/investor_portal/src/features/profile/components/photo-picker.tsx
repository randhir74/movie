"use client";

import { Camera, CircleAlert, Plus } from "lucide-react";
import { useId, useRef, useState } from "react";

import { PHOTO_ACCEPTED_TYPES, PHOTO_MAX_BYTES } from "../constants";
import { profileContent } from "../content";
import { getProfileErrorMessage } from "../errors";
import { useUploadPhoto } from "../hooks";
import { Avatar } from "./avatar";

const content = profileContent.aboutYou;

export interface PhotoPickerProps {
  initialPhotoUrl: string;
  /** For the initials shown while there is no photo. */
  name: string;
}

/** Round photo with a gold "+" badge; uploads as soon as a file is picked. */
export function PhotoPicker({ initialPhotoUrl, name }: PhotoPickerProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const errorId = useId();
  const uploadPhoto = useUploadPhoto();
  const [photoUrl, setPhotoUrl] = useState(initialPhotoUrl);
  const [validationError, setValidationError] = useState<string>();

  const errorMessage =
    validationError ?? (uploadPhoto.error ? getProfileErrorMessage(uploadPhoto.error) : undefined);
  const caption = uploadPhoto.isPending
    ? content.uploadingPhoto
    : photoUrl
      ? content.changePhoto
      : content.addPhoto;

  const handleFileChosen = (file: File | undefined) => {
    setValidationError(undefined);
    uploadPhoto.reset();
    if (!file) return;
    if (!(PHOTO_ACCEPTED_TYPES as readonly string[]).includes(file.type)) {
      setValidationError(profileContent.errors.photoType);
      return;
    }
    if (file.size > PHOTO_MAX_BYTES) {
      setValidationError(profileContent.errors.photoTooLarge);
      return;
    }
    uploadPhoto.mutate(file, { onSuccess: (response) => setPhotoUrl(response.photo_url) });
  };

  return (
    <div className="flex flex-col items-center gap-3">
      <button
        type="button"
        onClick={() => inputRef.current?.click()}
        disabled={uploadPhoto.isPending}
        aria-label={caption}
        aria-describedby={errorMessage ? errorId : undefined}
        className="relative rounded-full"
      >
        {photoUrl ? (
          <Avatar photoUrl={photoUrl} name={name} className="size-24" />
        ) : (
          <span className="grid size-24 place-items-center rounded-full border border-dashed border-line-strong bg-surface text-fg-muted">
            <Camera aria-hidden className="size-6" />
          </span>
        )}
        <span className="absolute right-0 bottom-0 grid size-7 place-items-center rounded-full bg-gold text-on-gold">
          <Plus aria-hidden className="size-4" />
        </span>
      </button>
      <span aria-hidden className="type-label-s text-fg-muted">
        {caption}
      </span>
      <input
        ref={inputRef}
        type="file"
        accept={PHOTO_ACCEPTED_TYPES.join(",")}
        className="sr-only"
        tabIndex={-1}
        aria-label={content.photoLabel}
        onChange={(event) => {
          handleFileChosen(event.target.files?.[0]);
          event.target.value = "";
        }}
      />
      {errorMessage && (
        <p id={errorId} className="field-error" role="alert">
          <CircleAlert aria-hidden />
          {errorMessage}
        </p>
      )}
    </div>
  );
}
