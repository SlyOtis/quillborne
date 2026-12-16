<script lang="ts">
  import { postProfileFriend } from '$lib/api'
  import type { Profile } from '$lib/api/types'
  import BaseDialog from './BaseDialog.svelte'
  import Button from '$components/ui/Button.svelte'
  import Field from '$components/ui/Field.svelte'

  let {
    isOpen = $bindable(false),
    friends = $bindable([] as Profile[])
  }: {
    /** Whether the dialog is showing. */
    isOpen: boolean
    /** The profiles of the friends, rewritten when one is added. */
    friends?: Profile[]
  } = $props()

  let address = $state('')
  let busy = $state(false)
  let error = $state<string | null>(null)

  async function add() {
    const wanted = address.trim()
    if (!wanted) return

    busy = true
    error = null
    try {
      const found = await postProfileFriend(wanted)
      if (!friends.some((entry) => entry.user_id === found.user_id)) friends = [...friends, found]
      address = ''
      isOpen = false
    } catch (reason) {
      error = reason instanceof Error ? reason.message : String(reason)
    } finally {
      busy = false
    }
  }
</script>

<BaseDialog bind:isOpen title="Add a friend" width="min(32rem, 94vw)">
  <div class="dnd-friend">
    <Field id="friend-address" label="Their email" error={error ?? undefined}>
      <input
        id="friend-address"
        type="email"
        placeholder="them@example.com"
        bind:value={address}
        disabled={busy}
        onkeydown={(event) => event.key === 'Enter' && add()}
      />
    </Field>
    <div class="dnd-friend-acts">
      <Button variant="ghost" disabled={busy} onclick={() => (isOpen = false)}>Not yet</Button>
      <Button variant="primary" loading={busy} disabled={!address.trim()} onclick={add}>Add</Button>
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

  .dnd-friend-acts {
    display: flex;
    flex-wrap: wrap;
    justify-content: flex-end;
    align-items: center;
    gap: var(--space-3);
  }
</style>
