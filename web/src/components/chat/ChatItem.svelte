<script lang="ts" module>
    import {marked} from 'marked';

    const escaped = (text: string) => text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

    marked.setOptions({
        breaks: true,
        gfm: true
    });

    marked.use({ renderer: { html: ({ text }) => escaped(text) } });

    function renderMarkdown(text: string): string {
        return marked(text) as string;
    }
</script>

<script lang="ts">
    import {format} from "date-fns";
    import {getRollMark, type LogItem} from "../../lib/chat";
    import {getAuthor, rollView} from "$lib/engine";
    import {collapse} from "$lib/collapse";
    import Button from "$components/ui/Button.svelte";
    let {logItem, showHidden}: {logItem: LogItem, showHidden: boolean} = $props()

    const own = $derived(logItem.type === 'roll' && logItem.data.author === getAuthor().author_name)
    const mark = $derived(logItem.type === 'roll' ? getRollMark(logItem.data) : '')

    let diceOpen = $state(false)
    let diceCut = $state(false)

    function readCut(body: HTMLElement) {
        if (!diceOpen) diceCut = body.scrollWidth > body.clientWidth + 1
    }

    const getLine = (body: HTMLElement) => parseFloat(getComputedStyle(body).lineHeight) || 0
</script>

{#snippet asked(query: string, at: Date)}
    {#if $rollView.times}
        <div class="chat-title">
            <span class="date">{format(at, 'MMM d h:mm')}</span>
        </div>
    {/if}
    <div class="query formatted-content">{@html renderMarkdown(query)}</div>
{/snippet}

{#snippet answered(at: Date)}
    <div class="chat-title">
        <span>Answer</span>
        {#if $rollView.times}<span class="date">{format(at, 'MMM d h:mm')}</span>{/if}
    </div>
{/snippet}

{#if logItem.type === 'chat'}
    {#if logItem.data.hidden}
        <li class="chat" class:hidden={!showHidden}>
            {@render asked(logItem.data.query, logItem.data.sentAt)}
            {@render answered(logItem.data.returnedAt)}
            <div class="response">
                <span>{logItem.data.response}</span>
            </div>
        </li>
    {:else}
        <li class="chat">
            {#if logItem.data.query}
                {@render asked(logItem.data.query, logItem.data.sentAt)}
            {/if}
            {#if logItem.data.message}
                {#if logItem.data.query}
                    {@render answered(logItem.data.returnedAt)}
                {/if}
                <div class="message" class:card={logItem.data.data?.type === 'item_card' || logItem.data.data?.type === 'npc_card'}>
                    <div class="formatted-content">
                        {@html renderMarkdown(logItem.data.message)}
                    </div>
                </div>
            {/if}
        </li>
    {/if}
{:else }
    <li class="roll" class:roll-own={own} data-at={logItem.createdAt.getTime()}>
        <div class="roll-bubble dnd-frame dnd-frame-sm">
            <b class="roll-total" class:roll-crit={mark === 'crit'} class:roll-fail={mark === 'fail'}>{logItem.data.total}</b>
            <span class="roll-lines">
                <h4>{logItem.data.text}</h4>
                {#if $rollView.detail === 'full'}
                    <span class="roll-by">
                        {#if logItem.data.formula}
                            <span class="roll-formula">{logItem.data.formula}</span>
                        {/if}
                        {#if logItem.data.details}
                            {@const dice = logItem.data.details.split(',').join(', ')}
                            <span class="roll-dice-hold">
                                <span class="roll-dice" class:roll-dice-open={diceOpen} title={dice} use:collapse={{ open: diceOpen, closed: getLine, onmeasure: readCut }}>{dice}</span>
                                {#if diceCut || diceOpen}
                                    <Button variant="plain" tone="ink" size="sm" expanded={diceOpen} onclick={() => (diceOpen = !diceOpen)}>{diceOpen ? 'Show fewer' : 'Show all'}</Button>
                                {/if}
                            </span>
                        {/if}
                    </span>
                {/if}
            </span>
            <span class="roll-when"><span class="roll-kind">{logItem.data.type}</span>{#if $rollView.times}<span>{format(logItem.data.rolledAt, 'h:mm')}</span>{/if}</span>
        </div>
    </li>
{/if}

<style>
    li {
        position: relative;
        display: flex;
        flex-direction: column;
        gap: var(--space-1);
        width: 100%;
        margin: 0;
        padding: 0;
        list-style: none;
        color: var(--ink);
    }

    .chat {
        align-items: stretch;
    }

    .chat-title {
        display: flex;
        align-items: baseline;
        gap: var(--space-2);
        padding-inline: var(--space-2);
        font-size: var(--text-xs);
        color: var(--ink-faint);
    }

    .chat-title:not(:first-child) {
        margin-top: var(--space-2);
    }

    .date {
        flex: none;
        font-variant-numeric: tabular-nums lining-nums;
        color: var(--ink-faint);
    }

    .query {
        align-self: stretch;
        padding-inline: var(--space-2);
        font-size: var(--text-sm);
        line-height: 1.45;
        color: var(--ink);
        overflow-wrap: anywhere;
    }

    .response,
    .message {
        align-self: stretch;
        padding-inline: var(--space-2);
        font-size: var(--text-sm);
        line-height: 1.5;
    }

    .response > span {
        color: var(--ink);
    }

    .hidden {
        display: none;
    }

    .message.card {
        max-width: 100%;
        padding: var(--space-4);
        background: var(--ground-raised);
        border-radius: var(--radius-lg);
    }

    .roll {
        align-items: stretch;
    }

    .roll-bubble {
        display: grid;
        grid-template-columns: auto minmax(0, 1fr) auto;
        align-items: center;
        gap: var(--space-3);
        width: 100%;
        padding: var(--space-2) var(--space-3);
        border-radius: var(--radius-sm);
        background: var(--ground-veil);
    }

    .roll-own .roll-bubble {
        background: var(--metal-wash);
    }

    h4 {
        margin: 0;
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-sm);
        font-weight: 600;
        letter-spacing: var(--tracking-tight);
        color: var(--ink);
    }

    .roll-by {
        display: flex;
        flex-wrap: wrap;
        align-items: baseline;
        gap: var(--space-1) var(--space-2);
        font-size: var(--text-xs);
    }

    .roll-formula {
        padding: 0 var(--space-2);
        border-radius: var(--radius-pill);
        background: var(--ground-veil);
        font-family: var(--font-mono);
        color: var(--ink-dim);
    }

    .roll-dice-hold {
        display: flex;
        flex: 1 1 0;
        flex-direction: column;
        align-items: flex-start;
        gap: var(--space-0);
        min-width: 0;
    }

    .roll-dice {
        display: block;
        align-self: stretch;
        overflow: hidden;
        font-family: var(--font-mono);
        text-overflow: ellipsis;
        white-space: nowrap;
        color: var(--ink-faint);
    }

    .roll-dice-open {
        white-space: normal;
        overflow-wrap: anywhere;
    }

    .roll-total {
        min-width: 2ch;
        font-family: var(--font-figures);
        font-variation-settings: var(--font-display-axes);
        font-size: var(--text-xl);
        font-weight: 600;
        font-variant-numeric: tabular-nums lining-nums;
        line-height: 1;
        text-align: center;
        color: var(--ink);
    }

    .roll-crit {
        color: var(--state-good);
    }

    .roll-fail {
        color: var(--state-bad);
    }

    .roll-lines {
        display: grid;
        gap: var(--space-1);
        min-width: 0;
    }

    .roll-when {
        display: flex;
        gap: var(--space-1);
        align-self: start;
        font-size: var(--text-xs);
        font-variant-numeric: tabular-nums lining-nums;
        white-space: nowrap;
        color: var(--ink-faint);
    }

    .roll-kind {
        text-transform: capitalize;
    }

    .formatted-content {
        color: var(--ink);
        line-height: 1.55;
        overflow-wrap: anywhere;
    }

    .formatted-content :global(h1),
    .formatted-content :global(h2),
    .formatted-content :global(h3),
    .formatted-content :global(h4) {
        margin: var(--space-3) 0 var(--space-1);
        font-family: var(--font-display);
        font-variation-settings: var(--font-display-axes);
        font-weight: 600;
        letter-spacing: var(--tracking-tight);
        color: var(--ink);
    }

    .formatted-content :global(:first-child) {
        margin-top: 0;
    }

    .formatted-content :global(:last-child) {
        margin-bottom: 0;
    }

    .formatted-content :global(strong) {
        font-weight: 600;
        color: var(--ink);
    }

    .formatted-content :global(em) {
        color: var(--ink-dim);
        font-style: italic;
    }

    .formatted-content :global(a) {
        color: var(--metal);
        text-decoration: underline;
        text-decoration-color: var(--metal-dim);
        text-underline-offset: 0.15em;
    }

    .formatted-content :global(a:hover) {
        color: var(--metal-bright);
    }

    .formatted-content :global(a[href^='#roll:']),
    .formatted-content :global(a[href^='#page:']),
    .formatted-content :global(a[href^='#pin:']),
    .formatted-content :global(a[href^='#player:']) {
        padding: 0 var(--space-1);
        border-radius: var(--radius-pill);
        background: var(--ground-veil);
        color: var(--ink-dim);
        text-decoration: none;
    }

    .formatted-content :global(a[href^='#roll:']:hover),
    .formatted-content :global(a[href^='#page:']:hover),
    .formatted-content :global(a[href^='#pin:']:hover) {
        background: var(--metal-wash);
        color: var(--metal-bright);
    }

    .formatted-content :global(a[href^='#player:']) {
        background: color-mix(in srgb, var(--verdigris) 14%, transparent);
        color: var(--verdigris);
        cursor: default;
    }

    .roll:global(.dnd-flash) .roll-bubble {
        animation: roll-flash 1.4s var(--ease);
    }

    @keyframes roll-flash {
        0%,
        40% {
            box-shadow: 0 0 0 var(--border-width) var(--metal);
        }

        100% {
            box-shadow: 0 0 0 var(--border-width) transparent;
        }
    }

    .formatted-content :global(ul),
    .formatted-content :global(ol) {
        margin: var(--space-2) 0;
        padding-left: var(--space-5);
    }

    .formatted-content :global(li) {
        display: list-item;
        margin: var(--space-1) 0;
        color: var(--ink);
    }

    .formatted-content :global(li::marker) {
        color: var(--ink-faint);
    }

    .formatted-content :global(p) {
        margin: var(--space-2) 0;
        color: var(--ink);
    }

    .formatted-content :global(img) {
        max-width: 100%;
        height: auto;
        margin: var(--space-2) 0;
        border-radius: var(--radius-md);
    }

    .formatted-content :global(code) {
        padding: var(--space-0) var(--space-1);
        border-radius: var(--radius-sm);
        background: var(--ground-veil);
        color: var(--ink);
        font-family: var(--font-mono);
        font-size: 0.9em;
    }

    .formatted-content :global(pre) {
        padding: var(--space-2) var(--space-3);
        overflow-x: auto;
        border-radius: var(--radius-md);
        background: var(--ground-veil);
    }

    .formatted-content :global(pre code) {
        padding: 0;
        background: none;
    }

    .formatted-content :global(blockquote) {
        margin: var(--space-3) 0;
        padding: var(--space-1) var(--space-3);
        border-left: var(--border-width) solid var(--stone);
        color: var(--ink-dim);
        font-family: var(--font-prose);
        font-style: italic;
    }
</style>
