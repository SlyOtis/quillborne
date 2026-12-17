<script lang="ts">
  import { getAssets, getSession, postCampaign, postFile, postObjectAsset } from '$lib/api'
  import type { MarMediaAsset } from '@nimling/marblocks/core'
  import { navigate } from "sly-svelte-location-router";
  import Button from "$components/ui/Button.svelte";
  import Field from "$components/ui/Field.svelte";
  import Glyph, { ACTION_GLYPHS } from "$components/ui/Glyph.svelte";
  import IconBtn from "$components/ui/IconBtn.svelte";
  import Shell from "$components/ui/Shell.svelte";
  import Portrait from "$components/ui/Portrait.svelte";
  import MediaDialog from "$components/MediaDialog.svelte";

  let name = $state("");
  let description = $state("");
  let picture = $state<MarMediaAsset | null>(null);
  let pictureDragActive = $state(false);
  let pictureOpen = $state(false);
  let error: string | null = $state(null);
  let isCreating = $state(false);
  let campaignId = $state<string | null>(null);

  let canCreate = $derived(name.trim().length > 0);

  function drag(event: DragEvent, active: boolean): boolean {
    event.preventDefault();
    return active;
  }

  async function postPicture(files: File[]) {
    const file = files.find((entry) => entry.type.startsWith('image/'));
    if (!file) return;

    error = null;

    try {
      picture = await postFile(file, { kind: 'user' });
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason);
    }
  }

  async function handlePictureDrop(event: DragEvent) {
    event.preventDefault();
    pictureDragActive = false;
    const files = event.dataTransfer?.files;
    if (files) await postPicture(Array.from(files));
  }

  async function createCampaign() {
    if (!canCreate) return;

    isCreating = true;
    error = null;

    try {
      const currentUser = getSession();
      if (!currentUser) {
        throw new Error('User not authenticated');
      }

      campaignId ??= await postCampaign({
        name: name.trim(),
        description: description.trim(),
        dm_id: currentUser.user_id,
        player_ids: [],
        character_ids: [],
        is_active: true,
        settings: {
          allow_character_editing: true,
          share_character_sheets: true,
          private_notes: true,
          experience_mode: 'milestone' as const
        }
      });

      if (picture) await postObjectAsset(picture.id, 'campaign', campaignId);

      navigate(`/main/campaign/${campaignId}`);
    } catch (err) {
      console.error("Failed to create campaign:", err);
      error = err instanceof Error ? err.message : "Failed to create campaign. Please try again.";
    } finally {
      isCreating = false;
    }
  }
</script>

<Shell title="New Campaign" width="narrow">
  <div class="raise">
    <header class="raise-crown">
      <h1 class="raise-name">New campaign</h1>
      <p class="raise-lede">Name the table, say what it is about, and give it a cover. Players join once it stands.</p>
    </header>

    <div class="raise-lines">
      <Field label="Campaign title" id="campaign-title" required>
        <input id="campaign-title" type="text" bind:value={name} disabled={isCreating} placeholder="The Ember Road" />
      </Field>

      <Field label="Description" id="campaign-description" help="Setting, tone, and what the party is pulled into.">
        <textarea
          id="campaign-description"
          rows="4"
          bind:value={description}
          disabled={isCreating}
          placeholder="Lamplighters are vanishing along the road to Hollowmere…"
        ></textarea>
      </Field>

      <div class="raise-field">
        <span class="raise-label">Cover</span>
        <button
          type="button"
          class="raise-drop raise-face"
          class:raise-drop-live={pictureDragActive}
          class:raise-face-held={Boolean(picture)}
          aria-label="Campaign image"
          disabled={isCreating}
          ondragover={(event) => (pictureDragActive = drag(event, true))}
          ondragleave={() => (pictureDragActive = false)}
          ondrop={handlePictureDrop}
          onclick={() => (pictureOpen = true)}
        >
          {#if picture}
            <span class="raise-face-glass"><Portrait src={picture.url} alt="Campaign" frame="square" size="fill" /></span>
          {:else}
            <span class="raise-drop-mark"><Glyph name="picture" /></span>
            <span class="raise-drop-note">Drop a picture, or pick one</span>
          {/if}
        </button>
      </div>
    </div>

    {#if error}
      <p class="raise-alarm" role="alert">{error}</p>
    {/if}

    <div class="raise-acts">
      <IconBtn title="Leave without creating" disabled={isCreating} onclick={() => navigate('/main')}><Glyph name={ACTION_GLYPHS.close} /></IconBtn>
      <Button variant="primary" loading={isCreating} disabled={!canCreate} onclick={createCampaign}>Create campaign</Button>
    </div>
  </div>
</Shell>

{#if pictureOpen}
  <MediaDialog
    kind="image"
    current={picture?.url}
    getAssets={(query, kind) => getAssets(query, kind, { kind: 'user' })}
    uploadFile={(file) => postFile(file, { kind: 'user' })}
    onclose={(asset) => {
      if (asset) picture = asset;
      pictureOpen = false;
    }}
  />
{/if}

<style>
  .raise {
    display: flex;
    flex-direction: column;
    gap: var(--space-6);
    width: 100%;
    max-width: var(--size-read-max);
    margin-inline: auto;
    min-width: 0;
  }

  .raise-crown {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
  }

  .raise-name {
    margin: 0;
    font-size: var(--text-3xl);
    line-height: 1.05;
    overflow-wrap: anywhere;
  }

  .raise-lede {
    margin: 0;
    color: var(--ink-dim);
  }

  .raise-lines {
    display: flex;
    flex-direction: column;
    gap: var(--space-5);
    min-width: 0;
  }

  .raise-field {
    display: grid;
    gap: var(--space-2);
    min-width: 0;
  }

  .raise-label {
    font-size: var(--text-sm);
    font-weight: 600;
    color: var(--ink-dim);
  }

  .raise-drop {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: var(--space-2);
    aspect-ratio: 5 / 2;
    padding: var(--space-5);
    min-width: 0;
    overflow: hidden;
    border: var(--border-hair) dashed var(--stone-light);
    border-radius: var(--radius-lg);
    background: color-mix(in srgb, var(--stone) 35%, transparent);
    text-align: center;
    transition: background-color var(--speed) var(--ease), border-color var(--speed) var(--ease);
  }

  .raise-drop:hover,
  .raise-drop-live {
    border-color: var(--metal);
    background: var(--metal-wash);
  }

  .raise-face-held {
    border-style: solid;
    border-color: transparent;
  }

  .raise-drop-mark {
    font-size: var(--text-lg);
    --raise-mark: var(--space-7);
    display: flex;
    align-items: center;
    justify-content: center;
    width: var(--raise-mark);
    aspect-ratio: 1;
    border-radius: var(--radius-pill);
    background: var(--ground-veil);
    color: var(--metal);
  }

  .raise-face {
    width: 100%;
    font: inherit;
    color: inherit;
    cursor: pointer;
  }

  .raise-face:disabled {
    cursor: progress;
  }

  .raise-face-glass {
    position: absolute;
    inset: 0;
    display: block;
  }

  .raise-face-glass :global(.dnd-portrait) {
    width: 100%;
    aspect-ratio: auto;
  }

  .raise-drop-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-dim);
    overflow-wrap: anywhere;
  }

  .raise-drop-live .raise-drop-note {
    color: var(--metal-bright);
  }

  .raise-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 12%, var(--ground-raised));
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .raise-acts {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: flex-end;
    gap: var(--space-3);
  }
</style>
