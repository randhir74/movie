import { routes } from "./routes";

export const siteConfig = {
  name: "FilmXFund",
  description:
    "Discover reviewed film projects, read their budgets, terms and risks, and invest in the stories you believe in.",
  url: process.env.NEXT_PUBLIC_SITE_URL ?? "http://localhost:3000",
  supportEmail: "support@filmxfund.com",
  legalLinks: {
    terms: { label: "Terms of use", href: routes.legal.terms },
    privacy: { label: "Privacy policy", href: routes.legal.privacy },
    riskDisclosure: { label: "Risk disclosure", href: routes.legal.riskDisclosure },
  },
} as const;
