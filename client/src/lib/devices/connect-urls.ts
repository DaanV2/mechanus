/** Where the page was opened, the parts of `window.location` used here */
export type PageLocation = Pick<Location, 'protocol' | 'hostname' | 'port'>;

/** Hosts that only mean "this machine", no use to another device */
function isLoopback(hostname: string): boolean {
  return (
    hostname === 'localhost' ||
    hostname.endsWith('.localhost') ||
    hostname === '[::1]' ||
    hostname.startsWith('127.')
  );
}

/**
 * The addresses another device can open the app on: the announced name first. The second is where this page was
 * opened, which is proven to work, and only on the server machine itself the addresses the server reports
 */
export function connectUrls(hosts: string[], location: PageLocation): string[] {
  const [name, ...addresses] = hosts;
  const others = isLoopback(location.hostname) ? addresses : [location.hostname];
  const port = location.port ? `:${location.port}` : '';

  const urls = [name, ...others]
    .filter(Boolean)
    .map((host) => `${location.protocol}//${host}${port}`);

  return [...new Set(urls)];
}
