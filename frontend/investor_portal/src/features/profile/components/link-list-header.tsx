export interface LinkListHeaderProps {
  title: string;
  /** e.g. "2 added" or "2 of 5". */
  count: string;
}

/** "SOCIAL PROFILES ……… 2 added" above a list of links. */
export function LinkListHeader({ title, count }: LinkListHeaderProps) {
  return (
    <div className="flex items-baseline justify-between gap-4">
      <h3 className="field-label">{title}</h3>
      <span className="type-label-s text-fg-subtle">{count}</span>
    </div>
  );
}
