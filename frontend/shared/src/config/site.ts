import { routes } from "./routes";

export const siteConfig = {
  name: "Filmera", // working name (OQ-020)
  /** The app's public URL, set in .env. */
  url: process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000",
  supportEmail: "support@filmxfund.com", // until the final domain exists (OQ-020)
  /** Images in each app's public/ folder. */
  images: {
    loginHero: "/images/login-hero.jpg",
  },
  legalLinks: {
    terms: { label: "Terms of use", href: routes.legal.terms },
    privacy: { label: "Privacy policy", href: routes.legal.privacy },
  },
} as const;
