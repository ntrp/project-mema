<script lang="ts" generics="T extends DiscoverMovieFilters">
	import RotateCcwIcon from '@lucide/svelte/icons/rotate-ccw';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import * as Sheet from '$lib/components/ui/sheet';
	import FacetAutocomplete from './FacetAutocomplete.svelte';
	import MultiSelect from '$lib/components/shared/filters/MultiSelect.svelte';
	import MovieRangeFilter from '../movies/MovieRangeFilter.svelte';
	import MovieSingleRangeFilter from '../movies/MovieSingleRangeFilter.svelte';
	import {
		contentRatingOptions,
		defaultMovieFilters,
		languageOptions,
		type DiscoverMovieFilters
	} from '../movies/discoverMovieFilters';
	import {
		defaultSeriesFilters,
		seriesStatusOptions,
		type DiscoverSeriesFilters
	} from '../series/discoverSeriesFilters';
	import { isSeries, type DiscoverControls } from './discoverControls';

	let { filters, facets, onChange, onQuery }: DiscoverControls<T> = $props();
	const id = $props.id();
	const signedFacets = ['genres', 'keywords'] as const;
	const series = $derived(isSeries(filters) ? filters : undefined);
	const dateLabel = $derived(series ? 'First air' : 'Release');
	let reset = $state(0);

	function patch(next: Partial<DiscoverSeriesFilters>) {
		onChange({ ...filters, ...next });
	}

	function resetFilters() {
		reset += 1;
		patch({ ...(series ? defaultSeriesFilters() : defaultMovieFilters()), sort: filters.sort });
	}
</script>

<Sheet.Content
	class="overflow-y-auto p-4 data-[side=right]:w-full data-[side=right]:sm:max-w-[420px]"
>
	<Sheet.Header class="flex-row items-center justify-between p-0 pr-10">
		<Sheet.Title class="font-semibold">{series ? 'Series' : 'Movie'} filters</Sheet.Title>
		<Sheet.Description class="sr-only"
			>Changes apply immediately. Reset keeps your sort order.</Sheet.Description
		>
		<Button variant="ghost" size="sm" onclick={resetFilters}
			><RotateCcwIcon aria-hidden="true" />Reset</Button
		>
	</Sheet.Header>

	<div class="grid gap-3">
		<div class="grid gap-2 min-[400px]:grid-cols-2">
			<div class="grid min-w-0 gap-2">
				<Label for="{id}-from">{dateLabel} from</Label>
				<Input
					id="{id}-from"
					type="date"
					value={filters.releaseDateFrom}
					oninput={(event) => patch({ releaseDateFrom: event.currentTarget.value })}
				/>
			</div>
			<div class="grid min-w-0 gap-2">
				<Label for="{id}-to">{dateLabel} to</Label>
				<Input
					id="{id}-to"
					type="date"
					value={filters.releaseDateTo}
					oninput={(event) => patch({ releaseDateTo: event.currentTarget.value })}
				/>
			</div>
		</div>

		{#key reset}
			<FacetAutocomplete
				id="{id}-studios"
				label="Studio"
				values={filters.studios}
				placeholder="Search studios"
				options={facets.studios.data ?? []}
				loading={facets.studios.isFetching}
				onQuery={(query) => onQuery('studios', query)}
				onChange={(studios) => patch({ studios })}
			/>
			{#each signedFacets as name (name)}
				{@const excluded = name === 'genres' ? 'withoutGenres' : 'withoutKeywords'}
				<FacetAutocomplete
					id="{id}-{name}"
					label={name === 'genres' ? 'Genres' : 'Keywords'}
					values={filters[name]}
					excludedValues={filters[excluded]}
					placeholder="Search {name}"
					options={facets[name].data ?? []}
					loading={facets[name].isFetching}
					onQuery={(query) => onQuery(name, query)}
					onChange={(included, removed) => patch({ [name]: included, [excluded]: removed })}
				/>
			{/each}
		{/key}
		<MultiSelect
			id="{id}-languages"
			label="Original language"
			values={filters.originalLanguages}
			options={languageOptions}
			placeholder="Select languages"
			onChange={(originalLanguages) => patch({ originalLanguages })}
		/>
		<MultiSelect
			id="{id}-ratings"
			label="Content rating"
			values={filters.contentRatings}
			options={contentRatingOptions}
			placeholder="Select ratings"
			onChange={(contentRatings) => patch({ contentRatings })}
		/>
		{#if series}
			<MultiSelect
				id="{id}-status"
				label="Status"
				values={series.status}
				options={seriesStatusOptions}
				placeholder="Select status"
				onChange={(status) => patch({ status })}
			/>
		{/if}
		<MovieRangeFilter
			label="Runtime"
			value={filters.runtime}
			min={0}
			max={400}
			unit="m"
			onChange={(runtime) => patch({ runtime })}
		/>
		<MovieRangeFilter
			label="TMDB score"
			value={filters.score}
			min={0}
			max={10}
			step={0.1}
			onChange={(score) => patch({ score })}
		/>
		<MovieSingleRangeFilter
			label="TMDB min vote count"
			value={filters.minVoteCount}
			min={0}
			max={1000}
			unit=" votes"
			onChange={(minVoteCount) => patch({ minVoteCount })}
		/>
	</div>
</Sheet.Content>
