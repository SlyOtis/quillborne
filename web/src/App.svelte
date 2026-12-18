<script lang="ts">
  import { getCampaign, getCharacter, getMonster, getProfile, getResource, getSpell, getVehicle, isCampaignPage, redirectToLogin, type ServiceFailure } from '$lib/api'
  import { getGuard, getRouteSteps, guardPage, routeError, type GuardedRow } from '$lib/guard'
  import type { AccessClaim } from '$lib/api/generated_auth'
  import {erroneousRoute, resolvedRoute, Router, type RouteComponent, type RouteGuard, type Routes} from "sly-svelte-location-router";
  import {onMount, onDestroy} from "svelte";
  import { get } from "svelte/store";
  import { authError, initializeAuth, isAuthenticated, isLoading, user } from "$lib/stores/auth.store";
  import EffectDefs from "$components/ui/EffectDefs.svelte";
  import Loader from "$components/ui/Loader.svelte";
  import Search from "$components/search/Search.svelte";
  import Dialogs from "$dialogs/Dialogs.svelte";
  import SoundManager from "$components/SoundManager.svelte";
  import Frame from "$components/Frame.svelte";
  import { handleGlobalKeydown } from "$lib/globalEvents";

  const requireSignIn: RouteGuard = async () =>
    get(isAuthenticated) ? null : redirectToLogin();

  resolvedRoute.subscribe(() => erroneousRoute.set(null));

  /** What the failed view says happened: a session read answered 404 is a profile this service does not hold, no answer is a service that did not answer, anything else an error it answered with. */
  function getFailureTitle(failure: ServiceFailure, session: boolean): string {
    if (session && failure.status === 404) return 'Your profile was not found on this service';
    if (failure.status === 0) return 'The service did not answer';
    return 'The service answered with an error';
  }

  function guardRow(at: number, key: (id: string) => string, read: (id: string) => Promise<GuardedRow>, verb: 'read' | 'write' = 'read', away?: (id: string) => string): RouteGuard {
    return async () => {
      if (!get(isAuthenticated)) return redirectToLogin();
      const id = getRouteSteps()[at] ?? '';
      if (!id || id === 'create') return null;
      return getGuard(key(id), () => read(id), verb, away?.(id));
    };
  }

  const guardCampaign = guardPage(() => `campaign/${getRouteSteps()[2]}`, guardRow(2, (id) => `campaign/${id}`, (id) => getCampaign(id, true)));

  type CampaignPageRow = { id: string; owner_id?: string; share_campaigns?: string[]; access?: AccessClaim };

  /** A page under a campaign: the reader needs read on the campaign and on the page, each as the api answers it, and the campaign in the path owns the page or has it shared into it, else the page is not found there. */
  const guardCampaignPage: RouteGuard = guardPage(() => `campaign/${getRouteSteps()[2]}.resource/${getRouteSteps()[4]}`, async () => {
    const campaignAnswer = await guardCampaign();
    if (campaignAnswer || get(erroneousRoute)) return campaignAnswer;
    const [, , campaignId, , id] = getRouteSteps();
    if (!id || id === 'create') return null;
    const read = getResource<CampaignPageRow>(id, true);
    const answer = await getGuard(`resource/${id}`, () => read, 'read');
    const row = answer || get(erroneousRoute) ? null : await read;
    if (!row || isCampaignPage(row, campaignId)) return answer;
    erroneousRoute.set({ error: 'Not found', path: get(resolvedRoute).path });
    return null;
  });
  const guardVehicle = guardRow(2, (id) => `vehicle/${id}`, (id) => getVehicle(id));
  const guardVehicleDesign = guardRow(2, (id) => `vehicle/${id}`, (id) => getVehicle(id, true), 'write', (id) => `/main/vehicles/${id}`);
  const guardCharacter = guardPage(() => `character/${getRouteSteps()[2]}`, guardRow(2, (id) => `character/${id}`, (id) => getCharacter(id, true)));

  /** A vessel docked on a sheet: the sheet is read as every dock route reads it, and the design stop needs write on the vessel, else the reader goes to its deck. */
  const guardDock: RouteGuard = async () => {
    const answer = await guardCharacter();
    const [, , characterId, , vehicleId, stop] = getRouteSteps();
    if (answer || get(erroneousRoute) || stop !== 'design') return answer;
    return getGuard(`vehicle/${vehicleId}`, () => getVehicle(vehicleId, true), 'write', `/main/character/${characterId}/dock/${vehicleId}`);
  };

  /** The creator opened for a campaign: the campaign is read with access and the reader needs read on it, as the character post into it demands. */
  const guardCreateCharacter: RouteGuard = async () => {
    if (!get(isAuthenticated)) return redirectToLogin();
    const id = new URLSearchParams(get(resolvedRoute).search ?? '').get('campaign');
    return id ? getGuard(`campaign/${id}`, () => getCampaign(id, true), 'read') : null;
  };

  const guardPlayer: RouteGuard = async () => {
    if (!get(isAuthenticated)) return redirectToLogin();
    const id = getRouteSteps()[2] ?? '';
    const settings = new URLSearchParams(get(resolvedRoute).search ?? '').get('tab') === 'settings';
    return getGuard(`profile/${id}`, () => getProfile(id, { access: true }), settings ? 'write' : 'read', `/main/player/${id}`);
  };

  const loaders: (() => Promise<unknown>)[] = [];

  function page(name: string, load: () => Promise<unknown>) {
    loaders.push(load);
    return async () => {
      try {
        return (await load()) as any;
      } catch (reason) {
        console.error(
          `[quillborne] "${name}" did not load. A stale dev server is the usual cause: stop it and run just dev.`,
          reason
        );
        throw reason;
      }
    };
  }

  const routes: Routes = {
    "/": {
      name: "root",
      component: page("MainPage", () => import("./pages/MainPage.svelte")),
      guard: async () => "/main"
    },
    "/main": {
      name: "main",
      component: page("MainPage", () => import("./pages/MainPage.svelte")),
      guard: requireSignIn
    },
    "/login": "/main",
    "/signup": "/main",
    "/main/create": "/main",
    "/main/create/character": {
      name: "character-create",
      component: page("CharacterCreatePage", () => import("./pages/CharacterCreatePage.svelte")),
      guard: guardCreateCharacter
    },
    "/main/sources/:kind/:id": {
      name: "source-view",
      component: page("SourcePage", () => import("./pages/SourcePage.svelte")),
      guard: requireSignIn
    },
    "/main/create/campaign": {
      name: "campaign-create",
      component: page("CampaignCreatePage", () => import("./pages/CampaignCreatePage.svelte")),
      guard: requireSignIn
    },
    "/main/character": "/main",
    "/main/character/:id": {
      name: "character-view",
      component: page("CharacterPage", () => import("./pages/CharacterPage.svelte")),
      guard: guardCharacter
    },
    "/main/scribe": {
      name: "scribe",
      component: page("ScribePage", () => import("./pages/ScribePage.svelte")),
      guard: requireSignIn
    },
    "/main/changelog": {
      name: "changelog",
      component: page("ChangelogPage", () => import("./pages/ChangelogPage.svelte")),
      guard: requireSignIn
    },
    "/main/user": {
      name: "user",
      component: page("PlayerPage", () => import("./pages/PlayerPage.svelte")),
      guard: async () => (get(isAuthenticated) ? `/main/player/${get(user)?.user_id}?tab=settings` : redirectToLogin())
    },
    "/main/player/:id": {
      name: "player-view",
      component: page("PlayerPage", () => import("./pages/PlayerPage.svelte")),
      guard: guardPlayer
    },
    "/main/campaign": "/main/campaigns",
    "/main/campaigns": {
      name: "campaigns-list",
      component: page("CampaignsPage", () => import("./pages/CampaignsPage.svelte")),
      guard: requireSignIn
    },
    "/main/campaign/:id": {
      name: "campaign-view",
      component: page("CampaignPage", () => import("./pages/CampaignPage.svelte")),
      guard: guardCampaign
    },
    "/main/vehicle": "/main/vehicles",
    "/main/vehicles": {
      name: "vehicles-list",
      component: page("VehiclesPage", () => import("./pages/VehiclesPage.svelte")),
      guard: requireSignIn
    },
    "/main/campaign/:id/vehicles": {
      name: "campaign-vehicles",
      component: page("VehiclesPage", () => import("./pages/VehiclesPage.svelte")),
      guard: guardCampaign
    },
    "/main/vehicles/:id": {
      name: "vehicle-view",
      component: page("VehiclePage", () => import("./pages/VehiclePage.svelte")),
      guard: guardVehicle
    },
    "/main/bestiary": {
      name: "bestiary",
      component: page("BestiaryPage", () => import("./pages/BestiaryPage.svelte")),
      guard: requireSignIn
    },
    "/main/monster": "/main/monsters",
    "/main/monsters": {
      name: "monsters-list",
      component: page("MonstersPage", () => import("./pages/MonstersPage.svelte")),
      guard: requireSignIn
    },
    "/main/monsters/new": {
      name: "monster-new",
      component: page("MonsterBuildPage", () => import("./pages/MonsterBuildPage.svelte")),
      guard: requireSignIn
    },
    "/main/monsters/:id": {
      name: "monster-view",
      component: page("MonsterPage", () => import("./pages/MonsterPage.svelte")),
      guard: guardRow(2, (id) => `monster/${id}`, getMonster)
    },
    "/main/monsters/:id/build": {
      name: "monster-build",
      component: page("MonsterBuildPage", () => import("./pages/MonsterBuildPage.svelte")),
      guard: guardRow(2, (id) => `monster/${id}`, (id) => getMonster(id, true), 'write', (id) => `/main/monsters/${id}`)
    },
    "/main/spell": "/main/spells",
    "/main/spells": {
      name: "spells-list",
      component: page("SpellsPage", () => import("./pages/SpellsPage.svelte")),
      guard: requireSignIn
    },
    "/main/spells/new": {
      name: "spell-new",
      component: page("SpellBuildPage", () => import("./pages/SpellBuildPage.svelte")),
      guard: requireSignIn
    },
    "/main/spells/:id": {
      name: "spell-view",
      component: page("SpellPage", () => import("./pages/SpellPage.svelte")),
      guard: guardRow(2, (id) => `spell/${id}`, getSpell)
    },
    "/main/spells/:id/build": {
      name: "spell-build",
      component: page("SpellBuildPage", () => import("./pages/SpellBuildPage.svelte")),
      guard: guardRow(2, (id) => `spell/${id}`, (id) => getSpell(id, true), 'write', (id) => `/main/spells/${id}`)
    }
  }

  for (const tail of ["dock", "dock/:vehicle", "dock/:vehicle/:stop"]) {
    routes[`/main/character/:id/${tail}`] = {
      name: "character-view",
      component: page("CharacterPage", () => import("./pages/CharacterPage.svelte")),
      guard: guardDock
    }
  }

  for (const stop of ["design", "crew", "history", "rules", "papers"]) {
    routes[`/main/vehicles/:id/${stop}`] = {
      name: `vehicle-${stop}`,
      component: page("VehiclePage", () => import("./pages/VehiclePage.svelte")),
      guard: stop === "design" ? guardVehicleDesign : guardVehicle
    }
  }

  const RESOURCE_PAGES: Record<string, { name: string; roll: RouteComponent; one: RouteComponent }> = {
    entries: {
      name: "Entry",
      roll: () => import("./pages/resource/EntryListPage.svelte"),
      one: () => import("./pages/resource/EntryPage.svelte")
    },
    items: {
      name: "Item",
      roll: () => import("./pages/resource/ItemListPage.svelte"),
      one: () => import("./pages/resource/ItemPage.svelte")
    },
    places: {
      name: "Place",
      roll: () => import("./pages/resource/PlaceListPage.svelte"),
      one: () => import("./pages/resource/PlacePage.svelte")
    },
    maps: {
      name: "Map",
      roll: () => import("./pages/resource/MapListPage.svelte"),
      one: () => import("./pages/resource/MapPage.svelte")
    },
    sessions: {
      name: "Session",
      roll: () => import("./pages/resource/SessionListPage.svelte"),
      one: () => import("./pages/resource/SessionPage.svelte")
    }
  };

  for (const [kind, held] of Object.entries(RESOURCE_PAGES)) {
    for (const under of [`/main/${kind}`, `/main/campaign/:id/${kind}`]) {
      routes[under] = {
        name: `${kind}-list`,
        component: page(`${held.name}ListPage`, held.roll),
        guard: under.startsWith('/main/campaign/') ? guardCampaign : requireSignIn
      };
      routes[`${under}/:resourceId`] = {
        name: `${kind}-view`,
        component: page(`${held.name}Page`, held.one),
        guard: under.startsWith('/main/campaign/') ? guardCampaignPage : guardPage(() => `resource/${getRouteSteps()[2]}`, guardRow(2, (id) => `resource/${id}`, (id) => getResource<CampaignPageRow>(id, true)))
      };
    }
  }

  let unsubscribeAuth: (() => void) | null = null;

  onMount(() => {
    unsubscribeAuth = initializeAuth();
    setTimeout(() => {
      for (const load of loaders) void load().catch(() => {});
    }, 2000);
  });

  onDestroy(() => {
    if (unsubscribeAuth) {
      unsubscribeAuth();
    }
  });

</script>

<svelte:window onkeydown={handleGlobalKeydown} />

<EffectDefs />
<Search />
<Dialogs />
<SoundManager />

{#if $isLoading}
  <div class="loading-screen">
    <Loader />
  </div>
{:else if $authError || $routeError}
  {@const failure = ($authError ?? $routeError)!}
  <div class="page-failed">
    <div class="page-broke" role="alert">
      <h2 class="dnd-heading">{getFailureTitle(failure, Boolean($authError))}</h2>
      <p class="page-broke-said">{failure.message}</p>
      <p class="page-broke-note">Nothing was signed out.{failure.status === 0 ? ' Try again once the service answers.' : ''}</p>
      <button type="button" class="page-broke-again" onclick={() => location.reload()}>Try again</button>
    </div>
  </div>
{:else}
  <svelte:boundary>
    <Frame>
      <Router {routes} fallback={() => import("./pages/NotFoundPage.svelte")}>
        <Loader />
      </Router>
    </Frame>

    {#snippet failed(error: unknown, reset: () => void)}
      <div class="page-broke" role="alert">
        <h2 class="dnd-heading">This page did not load</h2>
        <p class="page-broke-text">{error instanceof Error ? error.message : String(error)}</p>
        <p class="page-broke-note">
          If this followed a code change, the dev server is holding a stale module. Stop it and run
          <code>just dev</code> again.
        </p>
        <button type="button" class="page-broke-again" onclick={reset}>Try again</button>
      </div>
    {/snippet}
  </svelte:boundary>
{/if}

<style>
  .loading-screen {
    position: fixed;
    inset: 0;
    display: flex;
    background: var(--backdrop);
    z-index: 9999;
  }

  .page-broke {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-3);
    max-width: 70ch;
    margin: var(--space-8) auto;
    padding: var(--space-6);
    border: none;
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
  }

  .page-broke-text {
    margin: 0;
    font-family: var(--font-mono);
    font-size: var(--text-sm);
    color: var(--state-bad);
    overflow-wrap: anywhere;
  }

  .page-failed {
    display: grid;
    place-items: center;
    min-height: 100dvh;
    padding: var(--space-6);
  }

  .page-failed .page-broke {
    margin: 0;
  }

  .page-broke-said {
    margin: 0;
    color: var(--ink);
    overflow-wrap: anywhere;
  }

  .page-broke-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .page-broke-again {
    min-height: 2.25rem;
    padding: var(--space-2) var(--space-5);
    border: none;
    border-radius: var(--radius-pill);
    background: var(--metal);
    font-family: var(--font-body);
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink-on);
    cursor: pointer;
    transition: background-color var(--speed) var(--ease), transform var(--speed) var(--ease);
  }

  .page-broke-again:hover {
    background: var(--metal-bright);
  }

  .page-broke-again:active {
    transform: scale(0.98);
  }

  .page-broke-again:focus-visible {
    outline: none;
    box-shadow: var(--focus-ring);
  }
</style>
