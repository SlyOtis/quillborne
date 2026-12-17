<script lang="ts">
  import { getCampaignsQuery } from '$lib/api'
  import type { Song } from '$lib/api/types'
  import Fold from '$components/ui/Fold.svelte'
  import FrameBtn from '$components/ui/FrameBtn.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Menu from '$components/ui/Menu.svelte'
  import {
    cycleRepeat,
    dequeueSong,
    enqueueSong,
    getClock,
    library,
    moveSong,
    playing,
    playNext,
    playPrev,
    playSong,
    progress,
    queue,
    repeat,
    seekSong,
    shuffle,
    toggleShuffle,
    toggleSong,
    track
  } from '$lib/music'

  const campaignList = getCampaignsQuery()

  const { campaignId, search = '', onimport }: {
    /** The selected campaign, whose songs are the first group; empty when none is selected. */
    campaignId: string
    /** The text both song groups are filtered on. */
    search?: string
    /** Runs with the campaign an import goes to, empty for the reader's own songs, and the files dropped on that group. */
    onimport?: (campaignId: string, files: File[]) => void
  } = $props()

  let dragging = $state<string | null>(null)
  let queueOpen = $state(true)
  let shut = $state<string[]>([])

  const term = $derived(search.trim().toLowerCase())
  const table = $derived(campaignList.data.value.find((one) => one.id === campaignId) ?? null)
  const groups = $derived([
    ...(campaignId
      ? [
          {
            id: campaignId,
            title: table?.name ?? 'Campaign',
            add: `Import songs to ${table?.name ?? 'the campaign'}`,
            songs: $library.filter((one) => one.owner_id === campaignId)
          }
        ]
      : []),
    { id: '', title: 'Your own', add: 'Import your own songs', songs: $library.filter((one) => one.owner_id !== campaignId) }
  ])

  function toggle(id: string) {
    shut = shut.includes(id) ? shut.filter((one) => one !== id) : [...shut, id]
  }

  function drop(event: DragEvent, id: string) {
    event.preventDefault()
    dragging = null
    const files = Array.from(event.dataTransfer?.files ?? [])
    if (files.length > 0) onimport?.(id, files)
  }

  function press(song: Song) {
    if ($track?.id === song.id) toggleSong()
    else void playSong(song)
  }
</script>

<div class="dnd-playlist">
  <div class="dnd-scroll dnd-playlist-body">
    <Fold title="Queue" count={$queue.length} variant="row" open={queueOpen} ontoggle={() => (queueOpen = !queueOpen)}>
      {#if $queue.length === 0}
        <p class="dnd-playlist-empty">Nothing is queued.</p>
      {:else}
        <ol class="dnd-playlist-rows">
          {#each $queue as song, index (index)}
            <li class="dnd-playlist-row">
              <span class="dnd-playlist-name">{song.title}</span>
              <span class="dnd-playlist-time">{getClock(song.duration)}</span>
              <span class="dnd-playlist-acts">
                <Menu
                  label="Actions for {song.title}"
                  glyph="morevert"
                  groups={[{ title: song.title, items: [...(index === 0 ? [] : [{ value: 'up', label: 'Move up' }]), ...(index === $queue.length - 1 ? [] : [{ value: 'down', label: 'Move down' }]), { value: 'remove', label: 'Remove from the queue' }] }]}
                  onpick={(value) => (value === 'up' ? moveSong(index, -1) : value === 'down' ? moveSong(index, 1) : dequeueSong(index))}
                />
              </span>
            </li>
          {/each}
        </ol>
      {/if}
    </Fold>

    {#each groups as group (group.id)}
      {@const found = group.songs.filter((one) => one.title.toLowerCase().includes(term))}
      <Fold title={group.title} count={found.length} variant="row" open={!shut.includes(group.id)} ontoggle={() => toggle(group.id)}>
        <div
          class="dnd-playlist-drop"
          class:dnd-playlist-drop-live={dragging === group.id}
          role="region"
          aria-label="Song drop zone, {group.title}"
          ondragover={(event) => {
            event.preventDefault()
            dragging = group.id
          }}
          ondragleave={() => (dragging = null)}
          ondrop={(event) => drop(event, group.id)}
        >
          <div class="dnd-playlist-add">
            <p class="dnd-playlist-empty">
              {#if group.songs.length === 0}
                Nothing has been uploaded. Drop songs here.
              {:else if found.length === 0}
                No song answers to that.
              {:else}
                Drop songs here.
              {/if}
            </p>
            <span class="dnd-playlist-acts">
              <IconBtn title={group.add} onclick={() => onimport?.(group.id, [])}>
                <Glyph name="upload" />
              </IconBtn>
            </span>
          </div>
          {#if found.length > 0}
            <ol class="dnd-playlist-rows">
              {#each found as song (song.id)}
                <li class="dnd-playlist-row" class:dnd-playlist-row-on={$track?.id === song.id}>
                  <span class="dnd-playlist-acts">
                    <IconBtn
                      title={$track?.id === song.id && $playing ? 'Pause' : 'Play'}
                      tone={$track?.id === song.id ? 'ember' : 'metal'}
                      active={$track?.id === song.id}
                      onclick={() => press(song)}
                    >
                      <Glyph name={$track?.id === song.id && $playing ? 'pause' : 'play'} />
                    </IconBtn>
                  </span>
                  <span class="dnd-playlist-name">{song.title}</span>
                  <span class="dnd-playlist-time">{getClock(song.duration)}</span>
                  <span class="dnd-playlist-acts">
                    <Menu label="Actions for {song.title}" glyph="morevert" groups={[{ title: song.title, items: [{ value: 'queue', label: 'Add to the queue' }] }]} onpick={() => enqueueSong(song)} />
                  </span>
                </li>
              {/each}
            </ol>
          {/if}
        </div>
      </Fold>
    {/each}
  </div>

  <div class="dnd-playlist-player" aria-label="Now playing">
    <span class="dnd-playlist-name dnd-playlist-player-name" class:dnd-playlist-player-idle={!$track}>
      {$track?.title ?? 'Nothing is playing.'}
    </span>
    <input
      class="dnd-playlist-seek"
      type="range"
      min="0"
      max={$progress.length || 0}
      step="0.5"
      value={$progress.at}
      disabled={!$track}
      aria-label="Seek"
      oninput={(event) => seekSong(Number(event.currentTarget.value))}
    />
    <span class="dnd-playlist-player-row">
      <span class="dnd-playlist-time">{getClock($progress.at)}</span>
      <span class="dnd-playlist-acts dnd-playlist-player-acts">
        <IconBtn title={$shuffle ? 'Shuffle on' : 'Shuffle off'} active={$shuffle} onclick={toggleShuffle}>
          <Glyph name="shuffle" />
        </IconBtn>
        <FrameBtn title="Previous" disabled={!$track} onclick={() => void playPrev()}>
          <Glyph name="prev" />
        </FrameBtn>
        <span class="dnd-playlist-play">
          <FrameBtn
            title={$playing ? 'Pause' : 'Play'}
            tone="ember"
            disabled={!$track && $queue.length === 0}
            onclick={toggleSong}
          >
            <Glyph name={$playing ? 'pause' : 'play'} />
          </FrameBtn>
        </span>
        <FrameBtn title="Next" disabled={$queue.length === 0 && $repeat !== 'all'} onclick={() => void playNext()}>
          <Glyph name="next" />
        </FrameBtn>
        <IconBtn
          title={$repeat === 'one' ? 'Repeat one' : $repeat === 'all' ? 'Repeat all' : 'Repeat off'}
          active={$repeat !== 'off'}
          onclick={cycleRepeat}
        >
          <Glyph name={$repeat === 'one' ? 'repeatone' : 'repeat'} />
        </IconBtn>
      </span>
      <span class="dnd-playlist-time">{getClock($progress.length)}</span>
    </span>
  </div>
</div>

<style>
  .dnd-playlist {
    --playlist-pad: var(--space-4);
    --playlist-row: var(--space-7);
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }

  .dnd-playlist-drop {
    display: flex;
    flex-direction: column;
    gap: var(--space-1);
    margin-inline: calc(-1 * var(--space-2));
    padding-inline: var(--space-2);
    border-radius: var(--radius-md);
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-playlist-drop-live {
    background: var(--metal-wash);
  }

  .dnd-playlist-add {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--space-6);
    padding-inline-end: var(--space-2);
  }

  .dnd-playlist-add .dnd-playlist-empty {
    flex: 1;
    min-width: 0;
  }

  .dnd-playlist-body {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
  }

  .dnd-playlist-empty {
    margin: 0;
    color: var(--ink-faint);
    font-size: var(--text-sm);
  }

  .dnd-playlist-rows {
    display: flex;
    flex-direction: column;
    gap: var(--space-0);
    margin: 0;
    padding: 0;
    list-style: none;
  }

  .dnd-playlist-row {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-height: var(--playlist-row);
    padding: 0 var(--space-2);
    border: none;
    border-radius: var(--radius-md);
    transition: background-color var(--speed) var(--ease);
  }

  .dnd-playlist-row:hover {
    background: var(--ground-veil);
  }

  .dnd-playlist-row-on {
    background: var(--metal-wash);
  }

  .dnd-playlist-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .dnd-playlist-row-on .dnd-playlist-name {
    color: var(--metal-bright);
  }

  .dnd-playlist-time {
    flex: none;
    font-family: var(--font-figures);
    font-variant-numeric: tabular-nums lining-nums;
    font-size: var(--text-xs);
    color: var(--ink-faint);
  }

  .dnd-playlist-acts {
    display: flex;
    flex: none;
    height: var(--space-6);
  }

  .dnd-playlist-player {
    display: flex;
    flex: none;
    flex-direction: column;
    gap: var(--space-2);
    padding: var(--space-4) var(--playlist-pad) var(--playlist-pad);
    background: var(--ground-raised);
  }

  .dnd-playlist-player-name {
    flex: none;
    font-family: var(--font-display);
    font-variation-settings: var(--font-display-axes);
    font-weight: 600;
    letter-spacing: var(--tracking-tight);
    color: var(--ink);
  }

  .dnd-playlist-player-idle {
    font-family: inherit;
    font-weight: normal;
    letter-spacing: normal;
    color: var(--ink-faint);
  }

  .dnd-playlist-seek {
    width: 100%;
    height: var(--space-2);
    margin: 0;
    accent-color: var(--metal);
    cursor: pointer;
  }

  .dnd-playlist-seek:disabled {
    cursor: default;
    opacity: 0.5;
  }

  .dnd-playlist-player-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: var(--space-1);
    min-width: 0;
  }

  .dnd-playlist-player-acts {
    align-items: center;
    height: auto;
    gap: 0;
    min-width: 0;
  }

  .dnd-playlist-play {
    display: flex;
    font-size: calc(1em * 4 / 3);
  }
</style>
