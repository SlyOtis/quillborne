<script lang="ts">
  import StoredImage from './StoredImage.svelte'

  const {
    users,
    max = 5,
    onclick
  }: {
    /** The people drawn as overlapping discs, in order. */
    users: PresenceUser[]
    /** How many discs are drawn; the rest collapse into a count. */
    max?: number
    /** Runs with the person whose disc is pressed; given, every disc is a button. */
    onclick?: (user: PresenceUser) => void
  } = $props()

  const shown = $derived(users.slice(0, Math.min(users.length, max)))
  const rest = $derived(Math.max(0, users.length - shown.length))

  function getInitials(name: string): string {
    const parts = name.trim().split(/\s+/)
    const first = parts[0] ?? ''
    if (parts.length === 1) return first.slice(0, 2).toUpperCase()
    const last = parts[parts.length - 1] ?? ''
    return `${first.charAt(0)}${last.charAt(0)}`.toUpperCase()
  }
</script>

<script lang="ts" module>
  export interface PresenceUser {
    /** Unique key of the person. */
    id: string
    /** The name read on hover and cut to initials when there is no picture. */
    name: string
    /** The picture, when the person has one. */
    image?: string
    /** Marks the reader's own disc in ember and names it as theirs. */
    self?: boolean
  }
</script>

{#snippet face(user: PresenceUser)}
  {#if user.image}
    <StoredImage src={user.image} alt="" />
  {:else}
    <span class="dnd-presence-initials">{getInitials(user.name)}</span>
  {/if}
{/snippet}

<span class="dnd-presence">
  {#each shown as user, i (user.id)}
    {#if onclick}
      <button type="button" class="dnd-presence-item" class:dnd-presence-item-self={user.self} style:--presence-depth={-i} title={user.self ? `${user.name} (you)` : user.name} onclick={() => onclick(user)}>
        {@render face(user)}
      </button>
    {:else}
      <span class="dnd-presence-item" class:dnd-presence-item-self={user.self} style:--presence-depth={-i} title={user.self ? `${user.name} (you)` : user.name}>
        {@render face(user)}
      </span>
    {/if}
  {/each}
  {#if rest > 0}
    <span class="dnd-presence-item dnd-presence-overflow"><span class="dnd-presence-initials">+{rest}</span></span>
  {/if}
</span>

<style>
  .dnd-presence {
    display: inline-flex;
    align-items: center;
    isolation: isolate;
  }

  .dnd-presence-item {
    --presence-ring: var(--ground);
    position: relative;
    z-index: var(--presence-depth);
    display: inline-flex;
    flex: none;
    align-items: center;
    justify-content: center;
    inline-size: 2rem;
    block-size: 2rem;
    padding: 0;
    border: none;
    border-radius: var(--radius-pill);
    overflow: hidden;
    background: var(--ground-lift);
    box-shadow: 0 0 0 var(--border-width) var(--presence-ring);
    font-family: var(--font-body);
    font-size: var(--text-xs);
    font-weight: 600;
    color: var(--ink-dim);
    user-select: none;
    transition: transform var(--speed) var(--ease), color var(--speed) var(--ease);
  }

  .dnd-presence-item ~ .dnd-presence-item {
    margin-inline-start: calc(var(--space-2) * -1);
  }

  button.dnd-presence-item {
    cursor: pointer;
  }

  button.dnd-presence-item:hover {
    z-index: 3;
    color: var(--ink);
    transform: translateY(calc(var(--space-0) * -1));
  }

  button.dnd-presence-item:focus-visible {
    z-index: 3;
    outline: none;
    box-shadow: var(--focus-ring);
  }

  .dnd-presence-item-self {
    color: var(--ember-core);
    background: color-mix(in srgb, var(--ember) 28%, var(--ground-lift));
  }

  .dnd-presence-overflow {
    color: var(--ink);
  }

  .dnd-presence-item :global(img) {
    inline-size: 100%;
    block-size: 100%;
    object-fit: cover;
  }

  @media (max-width: 40rem) {
    .dnd-presence-item {
      inline-size: 2.75rem;
      block-size: 2.75rem;
    }

    .dnd-presence-item ~ .dnd-presence-item {
      margin-inline-start: var(--space-2);
    }

    .dnd-presence-item {
      font-size: var(--text-md);
    }
  }
</style>
