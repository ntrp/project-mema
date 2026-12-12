<script lang="ts">
	import CompassIcon from '@lucide/svelte/icons/compass';
	import { resolve } from '$app/paths';
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import { Button } from '$lib/components/ui/button';
	import type { BadgeVariant } from '$lib/components/ui/badge';
	import type { MediaItem, MediaType } from '$lib/settings/types';
	import PosterGrid from '$lib/components/app/discovery/PosterGrid.svelte';
	import MediaPosterCard from '$lib/components/app/media/posters/MediaPosterCard.svelte';

	interface Props {
		mediaType: MediaType;
		items: MediaItem[];
		loading?: boolean;
	}
	let { mediaType, items, loading = false }: Props = $props();
	const movies = $derived(mediaType === 'movie');
	const label = $derived(movies ? 'Movies' : 'Series');

	function status(item: MediaItem): { label: string; variant: BadgeVariant } {
		switch (item.rollup?.state ?? item.status) {
			case 'upgradeable':
				return { label: 'Upgradeable', variant: 'pending' };
			case 'partial':
				return { label: 'Partial', variant: 'pending' };
			case 'downloaded':
				return item.type === 'serie' && item.metadataStatus?.trim().toLowerCase() === 'continuing'
					? { label: 'Downloaded available episodes', variant: 'info' }
					: { label: 'Downloaded', variant: 'success' };
			case 'downloading':
				return { label: 'Downloading', variant: 'info' };
			default:
				return { label: 'Missing', variant: 'destructive' };
		}
	}
</script>

<PageHeading eyebrow={label} title="Added {label.toLowerCase()}" titleId="home-title" />
{#if loading || items.length}
	<PosterGrid {loading} loadingLabel="Loading {label.toLowerCase()}">
		{#each items as item (item.id)}
			<MediaPosterCard
				result={{
					title: item.title,
					type: item.type,
					year: item.year,
					posterPath: item.posterPath,
					overview: item.overview,
					releaseDate: item.releaseDate ?? item.firstAirDate
				}}
				detailsHref={movies
					? resolve('/movies/[id]', { id: item.id })
					: resolve('/series/[id]', { id: item.id })}
				status={status(item)}
			/>
		{/each}
	</PosterGrid>
{:else}
	<EmptyState
		title="No {label.toLowerCase()} added yet."
		class="min-h-60 items-center justify-center gap-4 text-center"
	>
		<Button href={resolve('/discover')}><CompassIcon aria-hidden="true" /> Discover</Button>
	</EmptyState>
{/if}
