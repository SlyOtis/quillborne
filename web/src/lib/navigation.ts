import { writable } from 'svelte/store';
import { resolvedRoute } from 'sly-svelte-location-router';
import { isResourceKind, RESOURCES } from './resources';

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

/** The short-hand terms a tab is narrowed to, read from its comma list in the address; a comma inside a term is kept as `\\,`. */
export function getQueryTerms(params: URLSearchParams, key: string): string[] {
  return (params.get(key) ?? '').split(/(?<!\\),/).map((one) => one.replaceAll('\\,', ',').trim()).filter(Boolean);
}

/** Adds a short-hand term to a tab's filter in the address, or takes it out when it is already there. */
export function putQueryTerm(key: string, term: string) {
  const held = getQueryTerms(new URLSearchParams(location.search), key);
  const next = held.includes(term) ? held.filter((one) => one !== term) : [...held, term];
  putQuery({ [key]: next.length ? next.map((one) => one.replaceAll(',', '\\,')).join(',') : null }, 'push');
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

/** A step of the trail the bar draws: the address it opens, or empty for a plain word, and its name. */
export type RouteCrumb = { id: string; title: string };

/** The steps a route sits under, from its section down, without the page itself; a page adds its own record's parents. */
export function getRouteCrumbs(path: string, campaigns: { id: string; name: string }[]): RouteCrumb[] {
  const [, main, first, second, third, fourth] = path.split('/');
  if (main !== 'main' || !first) return [];
  if ((first === 'spells' || first === 'monsters') && second) return [{ id: `/main/${first}`, title: first === 'spells' ? 'Spells' : 'Monsters' }];
  if (first === 'vehicles' && second) return [{ id: '/main/vehicles', title: 'The Dock' }];
  if (first === 'character' && second) return [{ id: '/main#characters', title: 'Characters' }];
  if (first === 'create' && second === 'character') return [{ id: '/main#characters', title: 'Characters' }];
  if (first === 'create' && second === 'campaign') return [{ id: '/main/campaigns', title: 'Campaigns' }];
  if (first === 'player' && second) return [{ id: '', title: 'Players' }];
  if (first === 'changelog') return [{ id: '/main/scribe', title: 'Scribe' }];
  if (first === 'campaign' && second) {
    const campaign = { id: `/main/campaign/${second}`, title: campaigns.find((one) => one.id === second)?.name ?? 'Campaign' };
    const steps = [{ id: '/main/campaigns', title: 'Campaigns' }];
    if (!third) return steps;
    if (third === 'vehicles') return [...steps, campaign];
    if (!isResourceKind(third)) return [...steps, campaign];
    return fourth ? [...steps, campaign, { id: `/main/campaign/${second}/${third}`, title: RESOURCES[third].many }] : [...steps, campaign];
  }
  if (isResourceKind(first) && second) return [{ id: `/main/${first}`, title: RESOURCES[first].many }];
  return [];
}
