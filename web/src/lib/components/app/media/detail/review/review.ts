import type { QueryClient } from '@tanstack/svelte-query';
import { client } from '$lib/api/client';
import type { components } from '$lib/api/generated/schema';
import { createLibraryCache } from '$lib/features/library/cache';
import { createReleaseCache } from '$lib/features/releases/cache';
import { mediaRatingProvider } from '../mediaDetail';

export type Review = components['schemas']['AnimeProviderReview'];
export type Field = components['schemas']['AnimeProviderField'];
export type Source = components['schemas']['AnimeProviderValue'];
export type Selection = components['schemas']['AnimeProviderSelection'];
export type Save = (_selection: Selection) => Promise<void>;
export type Strategy = components['schemas']['MediaNumberingStrategy'];

export const strategies = {
	tmdb_season_episode: 'TMDb seasons and episodes',
	tvdb_season_episode: 'TVDB seasons and episodes',
	anidb_absolute: 'AniDB absolute numbering',
	manual: 'Manual numbering'
} satisfies Record<Strategy, string>;

export function sourceName(value: Source) {
	const provider = mediaRatingProvider(value.providerName);
	return value.externalId ? `${provider} #${value.externalId}` : provider;
}

export function sourceChoice(row: Field, value: Source): Selection | undefined {
	if (!value.selectable || !value.mappingId || value.mappingId === row.selectedMappingId) return;
	switch (row.field) {
		case 'canonical':
		case 'title':
		case 'year':
		case 'releaseDate':
		case 'firstAirDate':
		case 'posterPath':
		case 'backdropPath':
			return { field: row.field, mappingId: value.mappingId };
	}
}

const path = '/media/items/{id}/provider-review';
const reviewKey = (id: string) => ['provider-review', id] as const;

export function reviewQuery(id: string) {
	return {
		queryKey: reviewKey(id),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data, error } = await client.GET(path, { params: { path: { id } }, signal });
			if (!data) throw new Error(error?.message || 'Could not load provider data.');
			return data;
		},
		gcTime: 0,
		retry: false,
		refetchOnWindowFocus: false
	};
}

export async function selectSource(cache: QueryClient, id: string, body: Selection) {
	const { data, error } = await client.PUT(path, { params: { path: { id } }, body });
	if (!data) throw new Error(error?.message || 'Could not save your selection.');
	cache.setQueryData(reviewKey(id), data);
	createReleaseCache(cache).remove(id);
	await createLibraryCache(cache).refreshItems();
}
