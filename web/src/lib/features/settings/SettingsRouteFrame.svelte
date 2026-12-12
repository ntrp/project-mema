<script lang="ts">
	import type { Snippet } from 'svelte';
	import { getAppShellContext } from '$lib/features/app/appShellContext';

	interface Props {
		children: Snippet;
		setup?: boolean;
	}

	let { children, setup = false }: Props = $props();
	const app = getAppShellContext();
</script>

{#if app.isAdmin}
	<section
		class="grid min-w-0 grid-cols-1 gap-4"
		aria-labelledby={setup ? undefined : 'settings-title'}
	>
		{@render children()}
	</section>
{/if}
