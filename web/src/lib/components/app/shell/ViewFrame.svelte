<script lang="ts">
	import { afterNavigate } from '$app/navigation';
	import { navigating, page } from '$app/state';
	import { useIsFetching } from '@tanstack/svelte-query';
	import type { Snippet } from 'svelte';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';

	let { children }: { children: Snippet } = $props();
	const initialRequests = useIsFetching({
		type: 'active',
		predicate: (query) => query.state.status === 'pending' && query.queryKey[1] !== 'autocomplete'
	});
	let entering = $state(true);
	const changing = $derived(
		navigating.to !== null && navigating.to.url.pathname !== page.url.pathname
	);
	const busy = $derived(changing || (entering && initialRequests.current > 0));

	afterNavigate(({ from, to }) => {
		if (from?.url.pathname !== to?.url.pathname) entering = true;
	});

	// Give the new route one frame to mount its queries. Later background work
	// and searches within the page should not restart the navigation indicator.
	$effect(settleView);
	function settleView() {
		if (!entering || busy) return;
		const frame = window.requestAnimationFrame(() => {
			entering = false;
		});
		return () => window.cancelAnimationFrame(frame);
	}
</script>

<div class="pointer-events-none sticky top-16 z-20 h-0" data-slot="view-progress">
	{#key page.url.pathname}
		<div class="h-[3px] overflow-hidden" aria-hidden="true">
			{#if busy}
				<div class="pending h-full bg-link"></div>
			{:else}
				<div class="complete h-full bg-link opacity-0"></div>
			{/if}
		</div>
	{/key}
	{#if busy}
		<div
			class="message mx-auto mt-2 w-fit rounded-full border border-border bg-popover px-4 py-1.5 shadow-lg"
		>
			<InlineSpinner label="Loading view…" />
		</div>
	{/if}
</div>
<div
	id="main-content"
	aria-busy={busy}
	tabindex="-1"
	class="relative isolate min-w-0 flex-1 scroll-mt-16 bg-background px-4 pt-5 pb-12 focus:outline-none sm:px-6 sm:pt-7 lg:px-7"
>
	{@render children()}
</div>

<style>
	.message {
		animation: appear 0s 220ms backwards;
	}
	@keyframes appear {
		from {
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: no-preference) {
		.pending {
			animation: loading 1.1s ease-in-out infinite;
		}
		.complete {
			animation: finish 300ms ease-out;
		}
	}
	@keyframes loading {
		from {
			transform: translateX(-100%) scaleX(0.35);
		}
		to {
			transform: translateX(100%) scaleX(0.35);
		}
	}
	@keyframes finish {
		from {
			transform: scaleX(0.6);
			transform-origin: left;
			opacity: 1;
		}
		to {
			transform: scaleX(1);
			transform-origin: left;
			opacity: 0;
		}
	}
</style>
