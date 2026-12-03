import Image from "next/image";

import { cn } from "@filmxfund/shared/lib/utils";

export interface AvatarProps {
  photoUrl: string;
  /** Used for the initials when there is no photo. */
  name: string;
  /** Size classes, e.g. "size-24". */
  className?: string;
}

/** Round profile photo, or the person's initials when there is none. Decorative: the name is shown beside it. */
export function Avatar({ photoUrl, name, className }: AvatarProps) {
  return (
    <span className={cn("avatar", className)}>
      {photoUrl ? (
        // The photo is served by the API's file storage; Next's optimizer isn't set up for it.
        <Image src={photoUrl} alt="" fill sizes="10rem" unoptimized className="object-cover" />
      ) : (
        <span aria-hidden>{initials(name)}</span>
      )}
    </span>
  );
}

function initials(name: string): string {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0]?.toUpperCase())
    .join("");
}
