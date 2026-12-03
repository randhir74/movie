import { siteConfig } from "@filmxfund/shared/config/site";

/** Copy for this app's own pages (landing, metadata, page titles). */
export const siteContent = {
  metadata: {
    title: siteConfig.name,
    description: "A home for film and entertainment talent.",
  },
  landing: {
    title: siteConfig.name,
    note: "Showcase your work, get discovered and find opportunities in film.",
    joinAsCreator: "Join as a creator",
  },
  pageTitles: {
    profile: "My profile",
  },
  notFoundAction: "Go to the home page",
} as const;
