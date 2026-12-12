<script lang="ts" generics="T extends DiscoverMovieFilters">
	import ArrowDownIcon from '@lucide/svelte/icons/arrow-down';
	import ArrowUpIcon from '@lucide/svelte/icons/arrow-up';
	import SlidersHorizontalIcon from '@lucide/svelte/icons/sliders-horizontal';
	import { Badge } from '$lib/components/ui/badge';
	import { Button } from '$lib/components/ui/button';
	import * as Select from '$lib/components/ui/select';
	import * as Sheet from '$lib/components/ui/sheet';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import {
		activeMovieFilterCount,
		movieSortDirection,
		movieSortKey,
		movieSortOptions,
		nextMovieSort,
		type DiscoverMovieFilters
	} from '../movies/discoverMovieFilters';
	import {
		activeSeriesFilterCount,
		seriesSortDirection,
		seriesSortKey,
		seriesSortOptions,
		nextSeriesSort
	} from '../series/discoverSeriesFilters';
	import DiscoverFilters from './DiscoverFilters.svelte';
	import { isSeries, type DiscoverControls } from './discoverControls';

	let controls: DiscoverControls<T> = $props();
	const filters = $derived(controls.filters);
	const series = $derived(isSeries(filters) ? filters : undefined);
	const kind = $derived(series ? 'series' : 'movie');
	const count = $derived(
		series ? activeSeriesFilterCount(series) : activeMovieFilterCount(filters)
	);
	const options = $derived(series ? seriesSortOptions : movieSortOptions);
	const sortKey = $derived((series ? seriesSortKey : movieSortKey)(filters.sort));
	const sortLabel = $derived(options.find((option) => option.key === sortKey)?.label);
	const ascending = $derived(
		(series ? seriesSortDirection : movieSortDirection)(filters.sort) === 'asc'
	);

	function chooseSort(key: string) {
		const sort = series
			? nextSeriesSort(filters.sort, seriesSortKey(key || sortKey))
			: nextMovieSort(filters.sort, movieSortKey(key || sortKey));
		controls.onChange({ ...filters, sort });
	}
</script>

<div class="flex flex-wrap items-center justify-end gap-2">
	<div class="flex items-center gap-1">
		<Select.Root type="single" allowDeselect bind:value={() => sortKey, chooseSort}>
			<Select.Trigger
				class="min-w-36"
				data-testid="{kind}-discover-sort"
				aria-label="Sort by {sortLabel}, {ascending ? 'ascending' : 'descending'}"
			>
				{sortLabel}
			</Select.Trigger>
			<Select.Content>
				{#each options as option (option.key)}
					<Select.Item value={option.key} label={option.label}>{option.label}</Select.Item>
				{/each}
			</Select.Content>
		</Select.Root>
		<IconButton
			size="icon"
			icon={ascending ? ArrowUpIcon : ArrowDownIcon}
			label={ascending ? 'Sort descending' : 'Sort ascending'}
			onclick={() => chooseSort(sortKey)}
		/>
	</div>
	<Sheet.Root>
		<Sheet.Trigger>
			{#snippet child({ props })}
				<Button {...props} variant="outline" data-testid="{kind}-discover-filters">
					<SlidersHorizontalIcon aria-hidden="true" />
					Filters
					{#if count}
						<Badge variant="secondary" class="min-w-5 px-1"
							>{count}<span class="sr-only"> active</span></Badge
						>
					{/if}
				</Button>
			{/snippet}
		</Sheet.Trigger>
		<DiscoverFilters {...controls} />
	</Sheet.Root>
</div>
