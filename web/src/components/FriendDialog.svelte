<script lang="ts">
  import { getCampaignCharacters, getProfiles, postProfileFriend, getCampaignsQuery } from '$lib/api'
  import type { Character, Profile } from '$lib/api/types'
  import { user, userProfile } from '$lib/stores/auth.store'
  import BaseDialog from './BaseDialog.svelte'
  import Button from '$components/ui/Button.svelte'
  import Dropdown, { type DropdownOption } from '$components/ui/Dropdown.svelte'
  import Field from '$components/ui/Field.svelte'
  import Presence, { type PresenceUser } from '$components/ui/Presence.svelte'

  const campaignList = getCampaignsQuery()

  let {
    isOpen = $bindable(false),
    friends = $bindable([] as Profile[])
  }: {
    /** Whether the dialog is showing. */
    isOpen: boolean
    /** The profiles of the friends, rewritten when one is added. */
    friends?: Profile[]
  } = $props()

  let typed = $state('')
  let picked = $state<string[]>([])
  let people = $state<Profile[]>([])
  let characters = $state<Character[]>([])
  let busy = $state(false)
  let error = $state<string | null>(null)

  const address = $derived(typed.includes('@') ? typed.trim() : '')
  const known = $derived(new Set([$user?.user_id, ...friends.map((one) => one.user_id)]))
  const options = $derived<DropdownOption[]>([
    ...people
      .filter((one) => !known.has(one.user_id))
      .map((one) => ({ value: one.user_id, label: getName(one), image: one.photo_url ?? '', group: 'Players' })),
    ...characters
      .filter((one) => !known.has(one.user_id))
      .flatMap((one) => {
        const owner = people.find((held) => held.user_id === one.user_id)
        return owner ? [{ value: `character:${one.id}`, label: `${one.metadata.name} (${getName(owner)})`, image: one.character?.info?.imageUrl ?? '', group: 'Characters' }] : []
      })
  ])
  const chosen = $derived<PresenceUser[]>(
    picked.flatMap((id) => {
      const one = people.find((held) => held.user_id === id)
      return one ? [{ id, name: getName(one), image: one.photo_url || undefined }] : []
    })
  )

  function getName(one: Profile): string {
    return one.display_name || one.email
  }

  $effect(() => {
    if (!isOpen) return
    typed = ''
    picked = []
    error = null
    void (async () => {
      try {
        const seated = await Promise.all(campaignList.data.value.map((one) => getCampaignCharacters(one.id).catch(() => [] as Character[])))
        const roll = seated.flat().filter((one, index, all) => all.findIndex((other) => other.id === one.id) === index)
        const ids = new Set<string>([
          ...($userProfile?.friends ?? []),
          ...campaignList.data.value.flatMap((one) => [one.dm_id, ...one.player_ids]),
          ...roll.map((one) => one.user_id)
        ])
        characters = roll
        people = await getProfiles([...ids])
      } catch (reason) {
        error = reason instanceof Error ? reason.message : String(reason)
      }
    })()
  })

  function setPicked(next: string[]) {
    picked = next
      .map((value) => (value.startsWith('character:') ? characters.find((held) => `character:${held.id}` === value)?.user_id ?? '' : value))
      .filter((id, index, all) => id && all.indexOf(id) === index)
  }

  async function add() {
    const wanted = [...picked.map((id) => people.find((one) => one.user_id === id)?.email ?? ''), address].filter(Boolean)
    if (wanted.length === 0) return

    busy = true
    error = null
    try {
      for (const email of wanted) {
        const found = await postProfileFriend(email)
        if (!friends.some((entry) => entry.user_id === found.user_id)) friends = [...friends, found]
      }
      isOpen = false
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }
</script>

<BaseDialog
  bind:isOpen
  title="Add a friend"
  description="Find someone you play with by their name or by a character of theirs, or type their email to send them a request."
  width="min(32rem, 94vw)"
>
  <div class="dnd-friend">
    <div class="dnd-friend-ways">
      <Field id="friend-players" label="From your tables" help="Players and characters you have sat with.">
        <Dropdown id="friend-players" label="Choose players" {options} values={picked} onpick={setPicked} disabled={busy || options.length === 0} />
      </Field>
      <Field id="friend-email" label="Or by email" help="Someone you have not played with yet.">
        <input id="friend-email" type="email" placeholder="them@example.com" bind:value={typed} disabled={busy} />
      </Field>
    </div>
    {#if chosen.length > 0}
      <div class="dnd-friend-chosen">
        <Presence users={chosen} max={8} />
        <span class="dnd-friend-count">{chosen.length} {chosen.length === 1 ? 'player' : 'players'} chosen</span>
      </div>
    {/if}
    {#if error}
      <p class="dnd-friend-error" role="alert">{error}</p>
    {/if}
  </div>
  {#snippet actions()}
    <Button variant="primary" loading={busy} disabled={picked.length === 0 && !address} onclick={add}>Add</Button>
  {/snippet}
</BaseDialog>

<style>
  .dnd-friend {
    display: grid;
    gap: var(--space-4);
    min-width: 0;
  }

  .dnd-friend-ways {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 14rem), 1fr));
    gap: var(--space-3);
    min-width: 0;
  }

  .dnd-friend-chosen {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    font-size: var(--text-sm);
  }

  .dnd-friend-count {
    color: var(--ink-dim);
  }

  .dnd-friend-error {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--state-bad);
  }
</style>
