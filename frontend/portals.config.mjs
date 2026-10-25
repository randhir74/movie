// @ts-check
/**
 * The portal apps in this workspace and how to run them. scripts/portals.mjs
 * reads this for `pnpm dev`, `pnpm build` and `pnpm start`.
 *
 * Each key is the app's folder (and package) name. To add a portal, create the
 * app folder and add it here.
 *
 * Environment (BACKEND_URL, NEXT_PUBLIC_SITE_URL) stays in each app's .env.local.
 *
 * @type {Record<string, { port: number }>}
 */
const portals = {
  investor_portal: { port: 3000 },
  partner_portal: { port: 3001 },
};

export default portals;
