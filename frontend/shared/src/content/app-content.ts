/** Copy for app-wide pages that don't belong to a single feature. */
export const appContent = {
  notFound: {
    eyebrow: "404",
    title: "This scene was cut.",
    description: "The page you’re looking for doesn’t exist or has moved.",
    action: "Explore films",
  },
  error: {
    title: "Something went wrong.",
    description: "We couldn’t load this page. No transactions were affected. Please try again.",
    action: "Try again",
  },
  placeholder: {
    eyebrow: "Coming soon",
  },
} as const;
