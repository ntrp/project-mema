<script lang="ts">
	import { mediaMembership, discoveryResultKey as resultKey } from './mediaMembership';
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import { onMount } from 'svelte';
	import type {
		DiscoverBlacklistItem,
		MediaDiscoverSection,
		MediaItem,
		MediaSearchResult
	} from '$lib/settings/types';
	import MediaPosterCard from '$lib/components/app/media/posters/MediaPosterCard.svelte';
	import PosterGrid from './PosterGrid.svelte';

	interface Props {
		section?: MediaDiscoverSection;
		mediaItems: MediaItem[];
		loading: boolean;
		loadingMore?: boolean;
		hasMore?: boolean;
		addingKey?: string;
		blacklistingKey?: string;
		actionLabel: string;
		canManage: boolean;
		blacklist: DiscoverBlacklistItem[];
		onAdd: (_candidate: MediaSearchResult) => void;
		onBlacklist: (_candidate: MediaSearchResult) => void;
		onLoadMore: () => void;
	}

	let {
		section,
		mediaItems,
		loading,
		loadingMore = false,
		hasMore = true,
		addingKey,
		blacklistingKey,
		actionLabel,
		canManage,
		blacklist,
		onAdd,
		onBlacklist,
		onLoadMore
	}: Props = $props();

	const isInLibrary = $derived(mediaMembership(mediaItems));
	const isBlacklisted = $derived(mediaMembership(blacklist));
	const results = $derived((section?.results ?? []).filter((result) => !isBlacklisted(result)));

	onMount(() => {
		const handleScroll = () => {
			const distanceToEnd =
				document.documentElement.scrollHeight - window.scrollY - window.innerHeight;
			if (!loading && !loadingMore && hasMore && distanceToEnd < 700) {
				onLoadMore();
			}
		};
		window.addEventListener('scroll', handleScroll, { passive: true });
		handleScroll();
		return () => window.removeEventListener('scroll', handleScroll);
	});
</script>

{#if loading}
	<PageHeading eyebrow="Discover" title="Loading section" />
	<PosterGrid loading loadingLabel="Loading section" />
{:else if !section}
	<EmptyState
		title="Discovery section not available"
		description="Could not load this discover section."
	/>
{:else}
	<PageHeading eyebrow="Discover" title={section.title} />

	{#if results.length > 0}
		<PosterGrid>
			{#each results as result (resultKey(result))}
				<MediaPosterCard
					{result}
					adding={addingKey === resultKey(result)}
					blacklisting={blacklistingKey === resultKey(result)}
					inLibrary={isInLibrary(result)}
					{actionLabel}
					showBlacklistAction={canManage}
					{onAdd}
					{onBlacklist}
				/>
			{/each}
		</PosterGrid>
		{#if loadingMore}
			<div class="flex justify-center pt-6 pb-2">
				<InlineSpinner label="Loading more" />
			</div>
		{/if}
	{:else}
		<EmptyState title="No results loaded" description="This section did not return any media." />
	{/if}
{/if}
