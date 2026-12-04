/** Exact browser-host policy. Only an explicitly configured HTTPS origin can
 * extend the local development host set. Host headers never choose a backend. */
export function allowedSiteHost(host: string, publicOrigin?: string): boolean {
  if (/^(?:127\.0\.0\.1|localhost|\[::1\])(?::\d{1,5})?$/i.test(host)) return true;
  if (!publicOrigin || !/^[A-Za-z0-9.-]+(?::443)?$/.test(host)) return false;
  try {
    const url = new URL(publicOrigin);
    return url.protocol === "https:" && !url.username && !url.password &&
      url.pathname === "/" && !url.search && !url.hash &&
      host.toLowerCase() === url.host.toLowerCase();
  } catch {
    return false;
  }
}
