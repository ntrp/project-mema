<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import DiscoverToolbar from '$lib/components/app/discovery/filters/DiscoverToolbar.svelte';
	import MovieDiscoverResults from '$lib/components/app/discovery/movies/MovieDiscoverResults.svelte';
	import { getAppShellContext } from '$lib/features/app/appShellContext';
	import { createMediaItemsQuery } from '$lib/features/library/queries.svelte';
	import {
		filtersFromParams,
		seriesFilterUrl,
		seriesQuery,
		type DiscoverSeriesFilters
	} from '$lib/components/app/discovery/series/discoverSeriesFilters';
	import {
		createDiscoverFacetQuery,
		createSeriesSearchQuery,
		type DiscoverFacet
	} from './search/queries.svelte';

	const app = getAppShellContext();
	const library = createMediaItemsQuery();
	const filters = $derived(filtersFromParams(page.url.searchParams));
	let genreInput = $state('');
	let studioInput = $state('');
	let keywordInput = $state('');
	const search = createSeriesSearchQuery(() => seriesQuery(filters, 1));
	const genres = createDiscoverFacetQuery('series', 'genres', () => genreInput);
	const studios = createDiscoverFacetQuery('series', 'studios', () => studioInput);
	const keywords = createDiscoverFacetQuery('series', 'keywords', () => keywordInput);
	const results = $derived(search.data?.pages.flatMap((result) => result.results ?? []) ?? []);

	function updateFilters(next: DiscoverSeriesFilters) {
		void goto(seriesFilterUrl(next), { replaceState: true, noScroll: true, keepFocus: true });
	}

	function setFacetInput(facet: DiscoverFacet, query: string) {
		if (facet === 'genres') genreInput = query;
		if (facet === 'studios') studioInput = query;
		if (facet === 'keywords') keywordInput = query;
	}

	function trackLoadMore(node: HTMLDivElement) {
		const observer = new IntersectionObserver(
			(entries) => entries.some((entry) => entry.isIntersecting) && void search.fetchNextPage(),
			{ rootMargin: '700px 0px' }
		);
		observer.observe(node);
		return () => observer.disconnect();
	}
</script>

<section class="grid min-w-0 gap-[18px]" aria-labelledby="discover-series-title">
	<PageHeading
		eyebrow="Discover"
		title="Series"
		titleId="discover-series-title"
		class="w-full max-sm:grid-cols-1"
	>
		{#snippet actions()}
			<div class="mt-1 sm:mt-5">
				<DiscoverToolbar
					{filters}
					facets={{ genres, studios, keywords }}
					onChange={updateFilters}
					onQuery={setFacetInput}
				/>
			</div>
		{/snippet}
	</PageHeading>

	<div class="grid min-w-0 content-start gap-4">
		<MovieDiscoverResults
			mediaLabel="series"
			{results}
			mediaItems={library.data ?? []}
			blacklist={app.discoverBlacklist}
			loading={search.isPending}
			loadingMore={search.isFetchingNextPage}
			hasSearched={!search.isPending}
			addingKey={app.addingKey}
			blacklistingKey={app.blacklistingKey}
			actionLabel={app.isAdmin ? 'Add' : 'Request'}
			canManage={app.isAdmin}
			onAdd={app.addMedia}
			onBlacklist={app.blacklistDiscoverMedia}
		/>
		{#if search.hasNextPage}
			<div class="min-h-8" {@attach trackLoadMore}>
				<span class="sr-only">Loading more series when visible</span>
			</div>
		{/if}
	</div>
</section>
