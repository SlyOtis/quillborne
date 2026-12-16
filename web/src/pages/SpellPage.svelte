<script lang="ts">
  import { deleteSpell, getCampaigns, getSpell, putSpell } from '$lib/api'
  import type { Campaign, Spell } from '$lib/api/types'
  import { getTheme, setTheme } from '$lib/dialogs/theme'
  import { user } from '$lib/stores/auth.store'
  import { anyDialogOpen, uiStore } from '$lib/stores/ui.store'
  import { onMount, setContext } from 'svelte'
  import { navigate, resolvedRoute } from 'sly-svelte-location-router'
  import AccessDialog, { getPublicClaim, PUBLIC_CLAIM, type AccessGrant } from '$components/AccessDialog.svelte'
  import BaseDialog from '$components/BaseDialog.svelte'
  import SpellBlock from '$components/spell/SpellBlock.svelte'
  import Button from '$components/ui/Button.svelte'
  import Glyph from '$components/ui/Glyph.svelte'
  import IconBtn from '$components/ui/IconBtn.svelte'
  import Shell from '$components/ui/Shell.svelte'

  setContext('dialogState', {
    get isAnyDialogOpen() {
      return $anyDialogOpen
    },
    setDialogState: uiStore.setDialogState
  })

  const steps = $derived($resolvedRoute.path.split('/').filter(Boolean))
  const asked = $derived(steps[0] === 'main' && steps[1] === 'spells' ? (steps[2] ?? '') : '')
  const me = $derived($user?.user_id ?? '')

  let spell = $state<Spell | null>(null)
  let table = $state<Campaign | null>(null)
  let missing = $state('')
  let error = $state<string | null>(null)
  let busy = $state(false)
  let sharing = $state(false)
  let deleting = $state(false)

  onMount(() => setTheme(getTheme()))

  $effect(() => {
    const id = asked
    if (!id || !me) return
    let live = true
    error = null
    void (async () => {
      try {
        const found = await getSpell(id)
        if (!live) return
        if (!found) {
          spell = null
          missing = 'That spell does not exist, or it is not shared with you.'
          return
        }
        const kept = await getCampaigns()
        if (!live) return
        table = kept.find((one) => one.id === found.owner_id) ?? null
        spell = found
        missing = ''
      } catch (reason) {
        if (live) error = reason instanceof Error ? reason.message : String(reason)
      }
    })()
    return () => {
      live = false
    }
  })

  const owned = $derived(Boolean(spell && spell.user_id === me))
  const where = $derived(
    table ? `Kept by ${table.name}` : owned ? (spell?.is_public ? 'Yours, shared with every player' : 'Yours alone') : 'Shared with every player'
  )

  async function share(grant: AccessGrant) {
    if (!spell) return
    busy = true
    error = null
    try {
      spell = await putSpell(spell.id, { is_public: grant.claims.includes(PUBLIC_CLAIM) })
      sharing = false
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }

  async function remove() {
    if (!spell) return
    busy = true
    try {
      await deleteSpell(spell.id)
      deleting = false
      navigate('/main/spells')
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
      busy = false
    }
  }
</script>

<Shell drawers title={spell?.name ?? 'Spell'} width="wide">
  {#if missing}
    <p class="rune-alarm" role="alert">{missing}</p>
  {:else if !spell}
    {#if error}
      <p class="rune-alarm" role="alert">{error}</p>
    {:else}
      <div class="dnd-loading" role="status" aria-label="Opening the spell"><span class="dnd-spinner"></span></div>
    {/if}
  {:else}
    <header class="rune-band">
      <div class="dnd-band-line">
        <span class="rune-lead">
          <IconBtn title="Back to the spells" onclick={() => navigate('/main/spells')}>
            <Glyph name="back" size="md" />
          </IconBtn>
          <p class="dnd-label rune-where">{where}</p>
        </span>
        {#if owned}
          <span class="dnd-band-acts">
            {#if !table}
              <IconBtn
                title="Access"
                active={spell.is_public}
                disabled={busy}
                onclick={() => (sharing = true)}
              >
                <Glyph name={spell.is_public ? 'reveal' : 'conceal'} size="md" />
              </IconBtn>
            {/if}
            <IconBtn title="Edit this spell" disabled={busy} onclick={() => navigate(`/main/spells/${spell?.id}/build`)}>
              <Glyph name="edit" size="md" />
            </IconBtn>
            <IconBtn title="Delete this spell" disabled={busy} onclick={() => (deleting = true)}>
              <Glyph name="remove" size="md" />
            </IconBtn>
          </span>
        {/if}
      </div>
    </header>

    {#if error}
      <p class="rune-alarm" role="alert">{error}</p>
    {/if}

    <SpellBlock {spell} />
  {/if}
</Shell>

{#if sharing && spell}
  <AccessDialog
    bind:isOpen={sharing}
    title="Access"
    description="You own this spell. Say who reads it."
    claims={[getPublicClaim(spell.is_public)]}
    selectedClaims={spell.is_public ? [PUBLIC_CLAIM] : []}
    accessOptions={['read']}
    claimsLabel="Readers"
    claimsDescription="Every player reads a spell shared with everyone; otherwise it stays yours."
    claimPlaceholder="Type who"
    confirmLabel="Save"
    {busy}
    {error}
    onconfirm={share}
  />
{/if}

<BaseDialog isOpen={deleting} onClose={() => (deleting = false)} title="Delete {spell?.name ?? 'this spell'}?" width="32rem">
  <div class="rune-doom">
    <p class="rune-note">The spell is gone for good, for everyone who could read it. Sheets that carry it keep their own copy.</p>
    <div class="rune-doom-acts">
      <Button variant="ghost" onclick={() => (deleting = false)}>Keep</Button>
      <Button variant="danger" loading={busy} onclick={remove}>Delete</Button>
    </div>
  </div>
</BaseDialog>

<style>
  .rune-band {
    padding-block: var(--space-2) var(--space-4);
  }

  .rune-lead {
    display: flex;
    align-items: center;
    gap: var(--space-2);
    min-width: 0;
  }

  .rune-where {
    margin: 0;
    min-width: 0;
  }

  .rune-alarm {
    margin: 0;
    padding: var(--space-3) var(--space-4);
    border-radius: var(--radius-md);
    background: color-mix(in srgb, var(--state-bad) 14%, transparent);
    font-size: var(--text-sm);
    color: var(--ink);
  }

  .rune-note {
    margin: 0;
    font-size: var(--text-sm);
    color: var(--ink-faint);
  }

  .rune-doom {
    display: flex;
    flex-direction: column;
    gap: var(--space-4);
    padding: var(--space-5);
  }

  .rune-doom-acts {
    display: flex;
    justify-content: flex-end;
    gap: var(--space-3);
  }
</style>
