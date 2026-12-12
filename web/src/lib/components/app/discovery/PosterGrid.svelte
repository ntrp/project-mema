<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Skeleton } from '$lib/components/ui/skeleton';
	interface Props {
		loading?: boolean;
		loadingLabel?: string;
		placeholderCount?: number;
		children?: Snippet;
	}
	let {
		loading = false,
		loadingLabel = 'Loading media',
		placeholderCount = 8,
		children
	}: Props = $props();
</script>

<div
	class="grid min-w-0 grid-cols-[repeat(auto-fill,minmax(min(100%,132px),1fr))] items-start gap-3 sm:grid-cols-[repeat(auto-fill,minmax(190px,220px))] sm:gap-5"
	role={loading ? 'status' : undefined}
	aria-label={loading ? loadingLabel : undefined}
>
	{#if loading}
		<span class="sr-only">{loadingLabel}</span>
		{#each Array.from({ length: placeholderCount }) as _, i (i)}
			<Skeleton class="aspect-2/3 min-w-0 rounded-md" aria-hidden="true" />
		{/each}
	{:else}
		{@render children?.()}
	{/if}
</div>
