<script lang="ts">
  import { deleteProfileFriend } from '$lib/api'
  import type { Profile } from '$lib/api/types'
  import Glyph, { ACTION_GLYPHS } from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Card from "$components/ui/Card.svelte";

  let {
    loading = false,
    friends = $bindable([] as Profile[])
  }: {
    /** Whether the hearth is still reading who the friends are. */
    loading?: boolean
    /** The profiles of the friends, rewritten when one is removed. */
    friends?: Profile[]
  } = $props();

  let busy = $state(false);
  let error = $state<string | null>(null);

  async function drop(userId: string) {
    busy = true;
    error = null;
    try {
      await deleteProfileFriend(userId);
      friends = friends.filter((entry) => entry.user_id !== userId);
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason);
    } finally {
      busy = false;
    }
  }
</script>

{#if loading}
  <div class="dnd-loading"><span class="dnd-spinner"></span></div>
{:else}
  {#if friends.length === 0}
    <div class="friends-empty">
      <span class="dnd-empty-mark"><Glyph name="character" /></span>
      <span>No friend has answered the call yet. Add one by their email to seat them at your table.</span>
    </div>
  {:else}
    <div class="friends-list">
      {#each friends as entry (entry.user_id)}
        <Card
          title={entry.display_name || entry.email}
          sub={entry.email}
          image={entry.photo_url}
          tone="metal"
        >
          {#snippet acts()}
            <IconBtn title="Remove this friend" disabled={busy} onclick={() => drop(entry.user_id)}><Glyph name={ACTION_GLYPHS.remove} /></IconBtn>
          {/snippet}
        </Card>
      {/each}
    </div>
  {/if}

  {#if error}
    <p class="friends-alarm" role="alert">{error}</p>
  {/if}
{/if}

<style>
  .friends-empty {
    display: flex;
    align-items: center;
    gap: var(--space-4);
    min-width: 0;
    padding: var(--space-4);
    border-radius: var(--radius-lg);
    background: var(--ground-raised);
    font-size: var(--text-sm);
    color: var(--ink-dim);
  }

  .friends-empty > .dnd-empty-mark {
    flex: none;
  }

  .friends-list {
    --friends-seat: 16rem;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(var(--friends-seat), 100%), 1fr));
    gap: var(--space-3);
    min-width: 0;
  }

  .friends-alarm {
    margin: var(--space-4) 0 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 12%, var(--ground-raised));
    font-size: var(--text-sm);
    color: var(--ink);
  }
</style>
