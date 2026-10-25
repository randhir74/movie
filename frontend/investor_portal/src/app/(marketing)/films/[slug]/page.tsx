import { Suspense } from "react";

import { PagePlaceholder } from "@filmxfund/shared/components/layout/page-placeholder";

export default function FilmDetailsPage({ params }: PageProps<"/films/[slug]">) {
  return (
    <Suspense>
      <FilmDetails params={params} />
    </Suspense>
  );
}

async function FilmDetails({ params }: Pick<PageProps<"/films/[slug]">, "params">) {
  const { slug } = await params;
  return <PagePlaceholder title="Film details" note={`Project: ${slug}`} />;
}
