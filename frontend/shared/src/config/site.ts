import { routes } from "./routes";

export const siteConfig = {
  name: "FilmXFund",
  /** This app's public URL; each portal app sets its own in .env. */
  url: process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000",
  supportEmail: "support@filmxfund.com",
  legalLinks: {
    terms: { label: "Terms of use", href: routes.legal.terms },
    privacy: { label: "Privacy policy", href: routes.legal.privacy },
    riskDisclosure: { label: "Risk disclosure", href: routes.legal.riskDisclosure },
  },
} as const;
