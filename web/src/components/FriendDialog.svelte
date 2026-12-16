<script lang="ts">
  import { getCampaignCharacters, getProfiles, postProfileFriend } from '$lib/api'
  import type { Character, Profile } from '$lib/api/types'
  import { user, userProfile } from '$lib/stores/auth.store'
  import { userCampaigns } from '$lib/stores/campaign.store'
  import BaseDialog from './BaseDialog.svelte'
  import Button from '$components/ui/Button.svelte'
  import Picker, { type Pick } from '$components/ui/Picker.svelte'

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
  let picked = $state<Pick[]>([])
  let people = $state<Profile[]>([])
  let characters = $state<Character[]>([])
  let busy = $state(false)
  let error = $state<string | null>(null)

  const address = $derived(typed.includes('@') ? typed.trim() : '')
  const known = $derived(new Set([$user?.user_id, ...friends.map((one) => one.user_id)]))
  const options = $derived<Pick[]>([
    ...people
      .filter((one) => !known.has(one.user_id))
      .map((one) => ({ id: one.user_id, mark: 'player', name: one.display_name || one.email, tone: 'person' as const })),
    ...characters
      .filter((one) => !known.has(one.user_id))
      .flatMap((one) => {
        const owner = people.find((held) => held.user_id === one.user_id)
        return owner ? [{ id: one.id, mark: 'character', name: `${one.metadata.name} (${owner.display_name || owner.email})`, tone: 'thing' as const }] : []
      })
  ])

  $effect(() => {
    if (!isOpen) return
    typed = ''
    picked = []
    error = null
    void (async () => {
      try {
        const seated = await Promise.all($userCampaigns.map((one) => getCampaignCharacters(one.id).catch(() => [] as Character[])))
        const roll = seated.flat().filter((one, index, all) => all.findIndex((other) => other.id === one.id) === index)
        const ids = new Set<string>([
          ...($userProfile?.friends ?? []),
          ...$userCampaigns.flatMap((one) => [one.dm_id, ...one.player_ids]),
          ...roll.map((one) => one.user_id)
        ])
        characters = roll
        people = await getProfiles([...ids])
      } catch (reason) {
        error = reason instanceof Error ? reason.message : String(reason)
      }
    })()
  })

  function setPicked(next: Pick[]) {
    picked = next
      .flatMap((tag) => {
        if (tag.mark === 'player') return [tag]
        const owner = people.find((one) => one.user_id === characters.find((held) => held.id === tag.id)?.user_id)
        return owner ? [{ id: owner.user_id, mark: 'player', name: owner.display_name || owner.email, tone: 'person' as const }] : []
      })
      .filter((tag, index, all) => all.findIndex((other) => other.id === tag.id) === index)
  }

  async function add() {
    const wanted = [...picked.map((tag) => people.find((one) => one.user_id === tag.id)?.email ?? ''), address].filter(Boolean)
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
    <Picker
      id="friend-search"
      label="Who"
      note="Players and characters from your tables, and your friends. An email is sent as it is."
      {picked}
      {options}
      onchange={setPicked}
      onquery={(next) => (typed = next)}
      placeholder="A name, a character or an email"
      disabled={busy}
    />
    {#if error}
      <p class="dnd-friend-error" role="alert">{error}</p>
    {/if}
    <div class="dnd-friend-acts">
      <Button variant="ghost" disabled={busy} onclick={() => (isOpen = false)}>Not yet</Button>
      <Button variant="primary" loading={busy} disabled={picked.length === 0 && !address} onclick={add}>Add</Button>
    </div>
  </div>
</BaseDialog>

<style>
  .dnd-friend {
    display: grid;
    gap: var(--space-4);
    min-width: 0;
    padding: var(--space-5);
  }

  .dnd-friend-error {
    margin: 0;
    font-size: var(--text-xs);
    color: var(--state-bad);
  }

  .dnd-friend-acts {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    align-items: center;
    gap: var(--space-3);
  }
</style>
