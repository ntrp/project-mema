<script lang="ts">
	import ResultCard from '$lib/components/app/search/ResultCard.svelte';
	import PosterGrid from '$lib/components/app/discovery/PosterGrid.svelte';
	import MediaPosterCard from '$lib/components/app/media/posters/MediaPosterCard.svelte';
	import { createPosterRowScroller } from '$lib/components/app/media/posters/posterRowScroller.svelte';
	import PosterRowControls from '$lib/components/app/media/posters/PosterRowControls.svelte';
	import MediaMonitorBookmark from '$lib/components/app/media/detail/MediaMonitorBookmark.svelte';
	import MediaReleaseDateValue from '$lib/components/app/media/detail/MediaReleaseDateValue.svelte';
	import type { MediaSearchResult } from '$lib/settings/types';
	import moon from './moon.svg?no-inline';
	import drift from './drift.svg?no-inline';
	import observatory from './observatory.svg?no-inline';
	import { Label } from '$lib/components/ui/label';
	import { Switch } from '$lib/components/ui/switch';
	import Examples from '../../Examples.svelte';
	import Preview from '../../Preview.svelte';

	let artwork = $state(true);
	let monitored = $state(true);
	const scroller = createPosterRowScroller();

	function trackPosters(node: HTMLDivElement) {
		return scroller.trackRow(node, 'posters').destroy;
	}
	let added = $state<string[]>(['Drift']);
	const titles: MediaSearchResult[] = [
		{
			type: 'movie',
			title: 'Moon Valley',
			year: 2025,
			posterPath: moon,
			overview: 'A pilot returns to a valley where the sun never rises.'
		},
		{
			type: 'serie',
			title: 'Drift',
			posterPath: drift,
			year: 2024,
			overview: 'Two friends set sail across the Pacific.'
		},
		{
			type: 'movie',
			title: 'The Observatory',
			posterPath: observatory,
			year: 2030,
			overview: 'A message arrives from beyond the stars.'
		},
		{
			type: 'serie',
			title: 'Signal',
			year: 2026,
			overview: 'A late-night radio host follows a mysterious transmission.'
		}
	];
</script>

<Preview>
	<h2 class="sr-only">Poster cards</h2>
	<div
		class="grid w-full min-w-0 max-w-2xl auto-cols-[min(85%,13rem)] grid-flow-col snap-x gap-5 overflow-x-auto px-1 py-3"
		{@attach trackPosters}
	>
		{#each titles as result (result.title)}
			{@const posterPath =
				artwork && result.posterPath
					? new URL(result.posterPath, window.location.href).href
					: undefined}
			<MediaPosterCard
				result={{ ...result, posterPath }}
				actionLabel="Add"
				inLibrary={added.includes(result.title)}
				unreleased={result.title === 'The Observatory'}
				onAdd={() => (added = [...added, result.title])}
			/>
		{/each}
	</div>
	{#snippet controls()}
		<span role="status" class="mr-auto text-sm">{added.length} in sample library</span>
		<Label><Switch bind:checked={artwork} />Artwork</Label>
		<PosterRowControls
			ariaLabel="Browse titles"
			{...scroller.edgeState('posters')}
			onScroll={(step) => scroller.scrollRow('posters', step)}
		/>
	{/snippet}
</Preview>

<Examples title="Monitoring and release dates">
	<MediaMonitorBookmark
		{monitored}
		status={monitored ? 'Monitored' : 'Not monitored'}
		hint={monitored ? 'Stop monitoring' : 'Start monitoring'}
		onToggle={() => (monitored = !monitored)}
	/>
	<MediaReleaseDateValue kind="cinema" label="Cinema" date="10 May 2025" />
	<MediaReleaseDateValue kind="digital" label="Digital" date="24 June 2025" />
	<MediaReleaseDateValue kind="physical" label="Physical" date="18 July 2025" />
</Examples>

<Examples
	title="Search results"
	description="Use a row when the title needs more context, such as a match in a search or a request."
>
	<div class="w-full">
		<ResultCard
			title={titles[0].title}
			subtitle="Movie · 2025"
			image={artwork ? moon : undefined}
			overview={titles[0].overview}
			tags={['Science fiction', 'Adventure']}
		/>
	</div>
</Examples>

<Examples title="Poster grid" description="Keep the grid in place while artwork loads.">
	<div class="w-full">
		<PosterGrid loading placeholderCount={2} loadingLabel="Loading sample posters" />
	</div>
</Examples>
