// Public, SEO-indexed pages: landing, explore, film details.
// Shared public navigation and footer go here once designed.
export default function MarketingLayout({ children }: LayoutProps<"/">) {
  return <main className="flex flex-1 flex-col">{children}</main>;
}
