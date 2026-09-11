/**
 * Base path the SPA is served under (vite.config.ts -> base).
 *
 * TanStack Router's <Link> and navigate() already prepend it, but raw URLs do not: window.open,
 * window.location, <a href> and <img src> are resolved by the browser against the origin. Building
 * them by hand produced links to "/workflows/..." that 404 because the app actually lives under
 * "/app".
 */
export const APP_BASE_PATH = (import.meta.env.BASE_URL || "/app/").replace(/\/+$/, "");

/** Builds an in-app URL for raw navigation or asset references. */
export function appPath(path: string): string {
  if (!path) return APP_BASE_PATH || "/";
  return `${APP_BASE_PATH}${path.startsWith("/") ? path : `/${path}`}`;
}
