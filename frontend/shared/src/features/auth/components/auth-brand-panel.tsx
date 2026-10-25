import { Logo } from "@filmxfund/shared/components/brand/logo";
import { cn } from "@filmxfund/shared/lib/utils";

import { authContent } from "../content";

const { quote, posters } = authContent.brandPanel;

/** Where each poster sits in the stack; the last one is in front. */
const posterPlacements = [
  "left-4 top-12 w-44 -rotate-6",
  "right-4 top-8 w-44 rotate-6",
  "inset-x-0 top-20 z-10 mx-auto w-52 border-gold/50",
];

export interface AuthBrandPanelProps {
  /** Small print under the quote, specific to the portal (e.g. the investor risk note). */
  note: string;
  className?: string;
}

/** Left-hand brand panel on auth screens: wordmark, poster stack, quote, portal note. */
export function AuthBrandPanel({ note, className }: AuthBrandPanelProps) {
  return (
    <aside
      className={cn(
        "flex-col justify-between gap-12 border-r border-line bg-sunken bg-spotlight p-16",
        className,
      )}
    >
      <Logo />

      <div aria-hidden className="relative mx-auto h-96 w-full max-w-sm">
        {posters.map((poster, index) => (
          <div key={poster.title} className={cn("poster-card absolute", posterPlacements[index])}>
            <p className="type-overline text-gold">{poster.eyebrow}</p>
            <p className="type-film-l text-fg">{poster.title}</p>
            <p className="type-body-s text-fg-muted">{poster.credit}</p>
          </div>
        ))}
      </div>

      <figure className="flex flex-col gap-4 border-t border-line pt-8">
        <blockquote className="type-h2 text-fg">
          “{quote.beforeHighlight}
          <em className="text-gold">{quote.highlight}</em>
          {quote.afterHighlight}”
        </blockquote>
        <figcaption className="type-body-s text-fg-muted">{note}</figcaption>
      </figure>
    </aside>
  );
}
