<script lang="ts">
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import type { MediaCollection, MediaItem, MediaSearchResult } from '$lib/settings/types';
	import MediaPosterCard from '$lib/components/app/media/posters/MediaPosterCard.svelte';

	interface Props {
		collection?: MediaCollection;
		mediaItems: MediaItem[];
		loading: boolean;
		addingKey?: string;
		actionLabel: string;
		onAdd: (_candidate: MediaSearchResult) => void;
	}

	let { collection, mediaItems, loading, addingKey, actionLabel, onAdd }: Props = $props();

	const libraryExternalKeys = $derived(
		new Set(
			(mediaItems ?? [])
				.map((item) => externalKey(item))
				.filter((key): key is string => Boolean(key))
		)
	);
	const libraryTitleKeys = $derived(new Set((mediaItems ?? []).map((item) => titleKey(item))));

	function resultKey(result: MediaSearchResult) {
		return `${result.type}:${result.externalProvider ?? ''}:${result.externalId ?? ''}:${result.title}:${result.year ?? ''}`;
	}

	function isInLibrary(result: MediaSearchResult) {
		const key = externalKey(result);
		return Boolean(key && libraryExternalKeys.has(key)) || libraryTitleKeys.has(titleKey(result));
	}

	function externalKey(item: MediaItem | MediaSearchResult) {
		if (!item.externalProvider || !item.externalId) {
			return undefined;
		}
		return `${item.type}:${clean(item.externalProvider)}:${clean(item.externalId)}`;
	}

	function titleKey(item: MediaItem | MediaSearchResult) {
		return `${item.type}:${clean(item.title)}:${item.year ?? ''}`;
	}

	function clean(value: string) {
		return value.trim().toLowerCase();
	}
</script>

{#if loading}
	<EmptyState
		title="Loading collection"
		description="Fetching collection media from the metadata provider."
	/>
{:else if !collection}
	<EmptyState title="Collection not available" description="Could not load this collection." />
{:else}
	<PageHeading
		eyebrow={collection.provider}
		title={collection.name}
		description={collection.overview}
	/>

	<section class="min-w-0" aria-labelledby="collection-results-title">
		<SectionHeading title="Collection media" titleId="collection-results-title">
			{#snippet actions()}
				<span>{collection.results.length} titles</span>
			{/snippet}
		</SectionHeading>
		<div
			class="-mx-3.5 mt-[-12px] grid auto-cols-[minmax(190px,220px)] grid-flow-col gap-5 overflow-x-auto overflow-y-hidden overscroll-x-contain snap-x snap-proximity scroll-px-3.5 px-3.5 pt-[18px] pb-5 [scrollbar-width:none] max-sm:mx-0 max-sm:auto-cols-[minmax(128px,150px)] max-sm:gap-3 max-sm:px-0 max-sm:pt-3.5 max-sm:pb-4 [&::-webkit-scrollbar]:hidden"
		>
			{#each collection.results as result (resultKey(result))}
				<MediaPosterCard
					{result}
					adding={addingKey === resultKey(result)}
					inLibrary={isInLibrary(result)}
					{actionLabel}
					{onAdd}
				/>
			{/each}
		</div>
	</section>
{/if}
