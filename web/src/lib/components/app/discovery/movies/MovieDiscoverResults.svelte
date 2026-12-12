<script lang="ts">
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import MediaPosterCard from '$lib/components/app/media/posters/MediaPosterCard.svelte';
	import { mediaMembership } from '../mediaMembership';
	import PosterGrid from '../PosterGrid.svelte';
	import type { DiscoverBlacklistItem, MediaItem, MediaSearchResult } from '$lib/settings/types';

	interface Props {
		mediaLabel?: 'movies' | 'series';
		results: MediaSearchResult[];
		mediaItems: MediaItem[];
		blacklist: DiscoverBlacklistItem[];
		loading: boolean;
		loadingMore: boolean;
		hasSearched: boolean;
		addingKey?: string;
		blacklistingKey?: string;
		actionLabel: string;
		canManage: boolean;
		onAdd: (_candidate: MediaSearchResult) => void;
		onBlacklist: (_candidate: MediaSearchResult) => void;
	}

	let {
		mediaLabel = 'movies',
		results,
		mediaItems,
		blacklist,
		loading,
		loadingMore,
		hasSearched,
		addingKey,
		blacklistingKey,
		actionLabel,
		canManage,
		onAdd,
		onBlacklist
	}: Props = $props();

	const isInLibrary = $derived(mediaMembership(mediaItems));
	const isBlacklisted = $derived(mediaMembership(blacklist));
	function resultKey(result: MediaSearchResult) {
		return `${result.type}:${result.externalProvider ?? ''}:${result.externalId ?? ''}:${result.title}`;
	}
</script>

{#if loading || results.length}
	<PosterGrid {loading} loadingLabel="Loading {mediaLabel}">
		{#each results as result (resultKey(result))}
			<MediaPosterCard
				{result}
				adding={addingKey === resultKey(result)}
				blacklisting={blacklistingKey === resultKey(result)}
				inLibrary={isInLibrary(result)}
				{actionLabel}
				showBlacklistAction={canManage && !isBlacklisted(result)}
				{onAdd}
				{onBlacklist}
			/>
		{/each}
	</PosterGrid>
	{#if loadingMore && !loading}
		<div class="flex justify-center pt-6 pb-2">
			<InlineSpinner label="Loading more" />
		</div>
	{/if}
{:else if hasSearched}
	<EmptyState title="No {mediaLabel} found" description="Adjust the filters and search again." />
{:else}
	<EmptyState
		title="Search {mediaLabel}"
		description="Use filters to browse {mediaLabel} from metadata providers."
	/>
{/if}
