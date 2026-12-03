import Image from "next/image";

import { siteConfig } from "@filmxfund/shared/config/site";

/** Muted film-set still that fades into the page, above the login heading. */
export function LoginHero() {
  return (
    <div className="relative -mb-4 h-40 overflow-hidden rounded-lg">
      <Image
        src={siteConfig.images.loginHero}
        alt=""
        fill
        priority
        sizes="(min-width: 640px) 500px, 100vw"
        className="object-cover"
      />
      <div aria-hidden className="absolute inset-0 bg-linear-to-b from-transparent to-canvas" />
    </div>
  );
}
