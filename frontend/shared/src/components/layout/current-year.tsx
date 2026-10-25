import { cacheLife } from "next/cache";

/**
 * Renders the current year. Reading the clock during prerender isn't allowed with
 * Cache Components, so the value is cached and refreshed daily.
 */
export async function CurrentYear() {
  "use cache";
  cacheLife("days");
  return <>{new Date().getFullYear()}</>;
}
