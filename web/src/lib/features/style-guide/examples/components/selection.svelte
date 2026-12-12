<script lang="ts">
	import { Card } from '$lib/components/ui/card';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import { Switch } from '$lib/components/ui/switch';
	import MovieRangeFilter from '$lib/components/app/discovery/movies/MovieRangeFilter.svelte';
	import MovieSingleRangeFilter from '$lib/components/app/discovery/movies/MovieSingleRangeFilter.svelte';
	import { Label } from '$lib/components/ui/label';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import MultiSelect from '$lib/components/shared/filters/MultiSelect.svelte';
	import Preview from '../../Preview.svelte';
	import Examples from '../../Examples.svelte';

	const genres = ['Drama', 'Mystery', 'Science fiction', 'Comedy'].map((label) => ({
		label,
		value: label
	}));
	const sorting = ['Popularity', 'Release date', 'Rating'];
	let selected = $state(['Drama']);
	let sort = $state('Popularity');
	let score = $state(7);
	let years = $state<[number, number]>([2000, 2020]);
	let compact = $state(false);
</script>

<Preview>
	<Card class="grid w-full max-w-lg gap-6 p-6">
		<div class="grid gap-1.5">
			<Label for="sort">Sort by</Label>
			<Choice id="sort" bind:value={sort} options={sorting} />
		</div>
		<MultiSelect
			id="genres"
			label="Genres"
			placeholder="Any genre"
			options={genres}
			values={selected}
			{compact}
			onChange={(values) => (selected = values)}
		/>
		<MovieSingleRangeFilter
			label="Minimum rating"
			min={0}
			max={10}
			value={score}
			unit="/10"
			onChange={(value) => (score = value)}
		/>
		<MovieRangeFilter
			label="Release year"
			min={1960}
			max={2030}
			value={years}
			onChange={(value) => (years = value)}
		/>
	</Card>
	{#snippet controls()}
		<Label><Switch bind:checked={compact} />Compact selection</Label>
		<Label><Checkbox />Include unreleased titles</Label>
	{/snippet}
</Preview>

<Examples title="Checkbox states">
	<Label><Checkbox checked />Selected</Label>
	<Label><Checkbox indeterminate />Partly selected</Label>
	<Label><Checkbox disabled />Unavailable</Label>
</Examples>
