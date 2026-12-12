import type { QueryClient } from '@tanstack/svelte-query';
import { client } from '$lib/api/client';
import { createLibraryCache } from '$lib/features/library/cache';
import { libraryKeys } from '$lib/features/library/queries.svelte';
import { createReleaseCache } from '$lib/features/releases/cache';
import type { EpisodeNumbers, NumberInput } from './episodeNumbers';

const endpoint = '/media/items/{id}/seasons/{seasonId}/episodes/{episodeId}/numbering';

export async function changeOverride(
	cache: QueryClient,
	path: EpisodeNumbers['path'],
	body?: NumberInput
) {
	const params = { path };
	const { data, error } = body
		? await client.PUT(endpoint, { params, body })
		: await client.DELETE(endpoint, { params });
	if (!data) throw new Error(error?.message || 'Could not update episode numbering. Try again.');
	await cache.cancelQueries({ queryKey: libraryKeys.items() });
	const library = createLibraryCache(cache);
	library.mapItems((item) => (item.id === path.id ? data : item));
	createReleaseCache(cache).remove(path.id);
	void library.refreshItems();
}
