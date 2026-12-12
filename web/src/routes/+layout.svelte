<script lang="ts">
	import { page } from '$app/state';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import favicon from '$lib/assets/favicon.svg';
	import { createAppQueryClient } from '$lib/app/query/queryClient';
	import AppShell from '$lib/components/app/shell/AppShell.svelte';
	import '../styles.css';

	let { children } = $props();
	const queryClient = createAppQueryClient();
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{#if page.route.id === '/style-guide/[[example]]'}
	{@render children()}
{:else}
	<QueryClientProvider client={queryClient}>
		<AppShell>
			{@render children()}
		</AppShell>
	</QueryClientProvider>
{/if}
