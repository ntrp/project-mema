<script lang="ts">
	import { preferredScrollBehavior } from '$lib/utils';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import { onMount } from 'svelte';
	import IconButton from './actions/IconButton.svelte';

	let visible = $state(false);

	onMount(() => {
		const handleScroll = () => {
			visible = window.scrollY > 700;
		};

		window.addEventListener('scroll', handleScroll, { passive: true });
		handleScroll();

		return () => window.removeEventListener('scroll', handleScroll);
	});

	function scrollToTop() {
		window.scrollTo({
			top: 0,
			behavior: preferredScrollBehavior()
		});
	}
</script>

{#if visible}
	<IconButton
		icon={ChevronUpIcon}
		label="Scroll to top"
		size="icon"
		class="fixed right-6 bottom-[calc(1.5rem+var(--tour-clearance,0rem))] z-[70] size-11 border-border bg-card/95 text-muted-foreground shadow-xl hover:bg-muted hover:text-foreground"
		onclick={scrollToTop}
	/>
{/if}
