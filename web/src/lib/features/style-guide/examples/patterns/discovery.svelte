<script lang="ts">
	import DiscoverToolbar from '$lib/components/app/discovery/filters/DiscoverToolbar.svelte';
	import { isSeries } from '$lib/components/app/discovery/filters/discoverControls';
	import {
		defaultMovieFilters,
		type DiscoverMovieFilters
	} from '$lib/components/app/discovery/movies/discoverMovieFilters';
	import { defaultSeriesFilters } from '$lib/components/app/discovery/series/discoverSeriesFilters';
	import { Label } from '$lib/components/ui/label';
	import { Switch } from '$lib/components/ui/switch';
	import Preview from '../../Preview.svelte';

	let filters = $state<DiscoverMovieFilters>({ ...defaultMovieFilters(), genres: ['Drama'] });
	let query = $state({ genres: '', studios: '', keywords: '' });

	function options(values: string[], search: string) {
		return {
			data: values
				.filter((value) => value.toLowerCase().includes(search.trim().toLowerCase()))
				.map((name) => ({ id: name, name }))
		};
	}
</script>

<Preview>
	<DiscoverToolbar
		{filters}
		facets={{
			studios: options(['Moon Valley Studios', 'North Star', 'Signal Pictures'], query.studios),
			genres: options(['Adventure', 'Comedy', 'Drama', 'Mystery', 'Science fiction'], query.genres),
			keywords: options(
				['Mountain', 'Space travel', 'Time travel', 'Treasure hunt'],
				query.keywords
			)
		}}
		onQuery={(name, value) => (query[name] = value)}
		onChange={(next) => (filters = next)}
	/>
	{#snippet controls()}
		<Label
			><Switch
				checked={isSeries(filters)}
				onCheckedChange={(series) =>
					(filters = series ? defaultSeriesFilters() : defaultMovieFilters())}
			/> Series mode</Label
		>
		<span class="text-sm text-muted-foreground"
			>Try “Adventure” in Genres or “Space” in Keywords.</span
		>
	{/snippet}
</Preview>
