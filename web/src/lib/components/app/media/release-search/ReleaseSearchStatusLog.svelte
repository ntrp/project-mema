<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import type { ReleaseSearchLogEntry } from '$lib/components/app/media/release-search/releaseSearchLog';

	interface Props {
		messages: ReleaseSearchLogEntry[];
	}

	let { messages }: Props = $props();

	let expanded = $state(false);
	const visibleMessage = $derived(messages.at(-1));
	const logId = $props.id();

	function scrollToLatest(node: HTMLElement) {
		if (messages.length) node.scrollTop = node.scrollHeight;
	}

	function lineText(entry?: ReleaseSearchLogEntry, index?: number) {
		if (!entry) {
			return 'Press search to start';
		}
		const prefix = entry.timestamp ? `[${entry.timestamp}] ` : '';
		if (!entry.resultMessage) {
			return `${prefix}${entry.message}`;
		}
		const branch = hasLaterResult(index) ? '├─ ' : '└─ ';
		const duration = entry.durationMs !== undefined ? ` --(${entry.durationMs}ms)--> ` : ' --> ';
		return `${prefix}${branch}${entry.message}${duration}${entry.resultMessage}`;
	}

	function hasLaterResult(index?: number) {
		if (index === undefined) {
			return false;
		}
		return messages.slice(index + 1).some((message) => message.resultMessage);
	}
</script>

{#snippet line(entry?: ReleaseSearchLogEntry, index?: number)}
	<span class="flex min-w-0 flex-1 items-center gap-2">
		<span class="truncate">{lineText(entry, index)}</span>
		{#if entry?.cacheHit}<Badge variant="success">cache hit</Badge>{/if}
	</span>
{/snippet}

<div class="min-w-0 rounded-md border bg-card font-mono text-xs">
	<Button
		variant="ghost"
		class="w-full justify-between px-3 text-left font-mono text-xs"
		aria-expanded={expanded}
		aria-controls={expanded ? logId : undefined}
		onclick={() => (expanded = !expanded)}
	>
		<span class="sr-only">Search log</span>
		{@render line(visibleMessage)}
		<ChevronDownIcon aria-hidden="true" class={expanded ? 'rotate-180' : ''} />
	</Button>
	{#if expanded}
		<!-- svelte-ignore a11y_no_noninteractive_tabindex (Keyboard users need to scroll the log.) -->
		<div
			id={logId}
			role="log"
			aria-label="Search history"
			tabindex="0"
			{@attach scrollToLatest}
			class="grid max-h-40 min-w-0 gap-1 overflow-y-auto border-t p-3 focus-visible:outline-ring"
		>
			{#each messages as message, index (message.id)}
				{@render line(message, index)}
			{/each}
		</div>
	{/if}
</div>
