<script lang="ts">
	import MediaPosterCard from '$lib/components/app/media/posters/MediaPosterCard.svelte';
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import PosterGrid from './PosterGrid.svelte';
	import type { DiscoverBlacklistItem } from '$lib/settings/types';

	interface Props {
		items: DiscoverBlacklistItem[];
		loading: boolean;
		removingId?: string;
		onRemove: (_item: DiscoverBlacklistItem) => void;
	}

	let { items, loading, removingId, onRemove }: Props = $props();
</script>

<PageHeading eyebrow="Discover" title="Blacklist" titleId="home-title" />

{#if !loading && items.length === 0}
	<EmptyState
		title="No blacklisted media"
		description="Use the hidden-eye action on discover cards to hide titles from discovery."
	/>
{:else}
	<PosterGrid {loading} loadingLabel="Loading blacklisted media">
		{#each items as item (item.id)}
			<MediaPosterCard
				result={item}
				blacklisting={removingId === item.id}
				onRestore={() => onRemove(item)}
			/>
		{/each}
	</PosterGrid>
{/if}
