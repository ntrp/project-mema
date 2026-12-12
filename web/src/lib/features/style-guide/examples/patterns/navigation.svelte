<script lang="ts">
	import AppNavSearch from '$lib/components/app/navigation/AppNavSearch.svelte';
	import * as Sidebar from '$lib/components/ui/sidebar';
	import type { MediaSearchResult } from '$lib/settings/types';
	import Preview from '../../Preview.svelte';
	import Examples from '../../Examples.svelte';

	const titles: MediaSearchResult[] = [
		{ title: 'Moon Valley', type: 'movie', year: 2025 },
		{ title: 'Paper Moon', type: 'serie', year: 2024 },
		{ title: 'After Hours', type: 'movie', year: 2020 }
	];
	let query = $state('');
	let message = $state('No title selected');
	const matches = $derived(
		titles.filter((title) => title.title.toLowerCase().includes(query.trim().toLowerCase()))
	);
</script>

<Preview>
	<div class="w-full max-w-lg">
		<AppNavSearch
			bind:searchQuery={query}
			groups={[{ sourceName: 'Sample library', sourceType: 'library', results: matches }]}
			loading={false}
			onSearch={() => {
				message = 'Searching sample library';
			}}
			onSelect={(result) => (message = 'Selected ' + result.title)}
			onAdvancedSearch={(value) => (message = 'Advanced search for ' + value)}
		/>
	</div>
	{#snippet controls()}
		<span class="text-sm" role="status">{message}</span>
	{/snippet}
</Preview>

<Examples
	title="Sidebar"
	description="The guide uses the app’s sidebar. Toggle it here or press Ctrl + B (Command + B on Mac)."
>
	<Sidebar.Trigger aria-label="Toggle guide sidebar" variant="outline" />
	<span class="text-sm">Toggle guide sidebar</span>
</Examples>
