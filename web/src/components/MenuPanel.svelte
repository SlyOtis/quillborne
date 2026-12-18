<script lang="ts">
  import type { SoundBoard } from '$lib/character.types'
  import { uiStore, menuView, soundBoard } from '$lib/stores/ui.store'
  import { currentCampaignId } from '$lib/stores/campaign.store'
  import { openLibrary } from '$lib/music'
  import { putQuery, query } from '$lib/navigation'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import SearchInput from '$components/ui/SearchInput.svelte'
  import MainMenu from '$components/MainMenu.svelte'
  import SoundBoardComponent from '$components/soundboard/SoundBoard.svelte'
  import Playlist from '$components/music/Playlist.svelte'

  const { onimport }: {
    /** Runs with the campaign an import goes to, empty for the reader's own songs, and the files handed in with it. */
    onimport?: (campaignId: string, files: File[]) => void
  } = $props()

  const soundBoardStore = $derived($soundBoard)

  const search = $derived($query.get('songSearch') ?? '')

  const scope = $derived($currentCampaignId ?? '')

  $effect(() => {
    if ($menuView === 'music') openLibrary(scope)
  })

  function handleSoundBoardChange(soundBoard: SoundBoard) {
    soundBoardStore?.set(soundBoard)
  }
</script>

<div class="dnd-menupanel">
  {#if $menuView === 'soundboard' && soundBoardStore}
    {@render head()}
    <div class="dnd-scroll dnd-menupanel-body">
      <SoundBoardComponent soundBoard={$soundBoardStore ?? null} onSoundBoardChange={handleSoundBoardChange} />
    </div>
  {:else if $menuView === 'soundboard'}
    {@render head()}
    <div class="dnd-menupanel-body">
      <div class="dnd-empty">
        <span class="dnd-empty-mark"><Glyph name="sound" /></span>
        <p class="dnd-menupanel-note">Open a character to use their sound board.</p>
      </div>
    </div>
  {:else if $menuView === 'music'}
    <header class="dnd-menupanel-rail">
      {@render back()}
    </header>
    <SearchInput value={search} onsearch={(next) => putQuery({ songSearch: next || null })} placeholder="Search the songs..." label="Search songs" variant="band" />
    <div class="dnd-menupanel-body dnd-menupanel-body-flush">
      <Playlist campaignId={scope} {search} {onimport} />
    </div>
  {:else}
    <MainMenu />
  {/if}
</div>

{#snippet back()}
  <IconBtn title="Back to the navigator" onclick={uiStore.openMenu}>
    <Glyph name="back" />
  </IconBtn>
  <span class="dnd-menupanel-close"><IconBtn title="Close the menu" onclick={uiStore.toggleMenu}><Glyph name="close" /></IconBtn></span>
{/snippet}

{#snippet head()}
  <header class="dnd-menupanel-head">
    {@render back()}
  </header>
{/snippet}

<style>
  .dnd-menupanel {
    --menu-pad: var(--space-4);
    --menu-row: 2.6rem;

    display: flex;
    flex-direction: column;
    width: 100%;
    height: 100%;
    overflow: hidden;
  }

  .dnd-menupanel-head {
    padding: var(--space-2) var(--space-2) 0;
  }

  .dnd-menupanel-close {
    display: none;
  }

  @media (max-width: 860px) {
    .dnd-menupanel-close {
      display: flex;
    }
  }

  .dnd-menupanel-rail {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-1);
    min-height: var(--menu-row);
    padding: var(--space-2) var(--space-2) 0;
  }

  .dnd-menupanel-body {
    flex: 1;
    min-height: 0;
    padding: var(--menu-pad);
  }

  .dnd-menupanel-note {
    margin: 0;
  }

  .dnd-menupanel-body-flush {
    display: flex;
    flex-direction: column;
    padding: 0;
  }
</style>
