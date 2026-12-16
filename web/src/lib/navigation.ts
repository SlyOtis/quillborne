import { writable } from 'svelte/store';
import { resolvedRoute } from 'sly-svelte-location-router';

export const sidebarStore = writable<boolean>(false);

export const query = writable(new URLSearchParams(location.search));

resolvedRoute.subscribe(() => queueMicrotask(() => query.set(new URLSearchParams(location.search))));

export function putQuery(changes: Record<string, string | null>, entry: 'push' | 'replace' = 'replace') {
  const next = new URLSearchParams(location.search);
  for (const [key, value] of Object.entries(changes)) {
    if (value) next.set(key, value);
    else next.delete(key);
  }
  const search = next.toString();
  if (search === location.search.slice(1)) return;
  const address = `${location.pathname}${search ? `?${search}` : ''}`;
  if (entry === 'push') history.pushState(null, '', address);
  else history.replaceState(history.state, '', `${address}${location.hash}`);
  query.set(next);
}

export function putHash(mark: string) {
  if (!mark || location.hash === `#${mark}`) return;
  history.replaceState(history.state, '', `${location.pathname}${location.search}#${mark}`);
}

export function getSlug(title: string): string {
  return title
    .normalize('NFKD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
}
