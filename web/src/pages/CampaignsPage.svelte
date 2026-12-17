<script lang="ts">
  import { getCampaigns } from '$lib/api'
  import { onMount, setContext } from 'svelte'
  import { navigate } from 'sly-svelte-location-router'
  import { putQuery, query } from '$lib/navigation'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import { userCampaigns } from '$lib/stores/campaign.store'
  import { anyDialogOpen, postNotice, uiStore } from '$lib/stores/ui.store'
  import Glyph, { ACTION_GLYPHS } from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Shell from '$components/ui/Shell.svelte'
  import CampaignsPanel from './main/CampaignsPanel.svelte'

  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen
    },
    setDialogState: uiStore.setDialogState
  })

  let loading = $state(true)
  const search = $derived($query.get('q') ?? '')

  onMount(async () => {
    setTheme(getTheme())

    try {
      userCampaigns.set(await getCampaigns())
    } catch (reason) {
      postNotice(reason instanceof Error ? reason.message : 'The archive did not answer')
    } finally {
      loading = false
    }
  })

  function createCampaign() {
    navigate('/main/create/campaign')
  }
</script>

<Shell {loading} drawers title="Campaigns" width="wide">
  <div class="camps">
    <header class="camps-crown">
      <div class="camps-words">
        <h1 class="camps-name">Campaigns</h1>
        <p class="camps-lede">{$userCampaigns.length} under way</p>
      </div>
      <IconBtn title="Start a new campaign" onclick={createCampaign}><Glyph name={ACTION_GLYPHS.add} /></IconBtn>
    </header>

    <section class="camps-part" aria-label="Campaigns">
      <input
        type="search"
        class="dnd-search camps-search"
        placeholder="Search campaigns"
        aria-label="Search campaigns"
        value={search}
        oninput={(event) => putQuery({ q: event.currentTarget.value || null })}
      />
      <CampaignsPanel {search} />
    </section>
  </div>
</Shell>

<style>
  .camps {
    display: grid;
    gap: var(--space-6);
    min-width: 0;
  }

  .camps-crown {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    justify-content: space-between;
    gap: var(--space-4);
    min-width: 0;
  }

  .camps-words {
    display: grid;
    gap: var(--space-1);
    min-width: 0;
  }

  .camps-name {
    margin: 0;
    font-size: var(--text-3xl);
    line-height: 1.05;
  }

  .camps-lede {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .camps-part {
    display: grid;
    gap: var(--space-5);
    min-width: 0;
  }

  .camps-search {
    --camps-search: calc(var(--space-8) * 4.5);
    width: min(100%, var(--camps-search));
    min-height: var(--space-6);
  }
</style>
