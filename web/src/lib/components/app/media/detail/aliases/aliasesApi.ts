import type { QueryClient } from '@tanstack/svelte-query';
import { client } from '$lib/api/client';
import { createLibraryCache } from '$lib/features/library/cache';
import { libraryKeys } from '$lib/features/library/queries.svelte';
import { createReleaseCache } from '$lib/features/releases/cache';
import type { AliasChange } from './aliases';

function request(id: string, change: AliasChange, signal: AbortSignal) {
	if (change.action === 'create') {
		return client.POST('/media/items/{id}/aliases', {
			params: { path: { id } },
			body: change.body,
			signal
		});
	}
	const params = { path: { id, aliasId: change.id } };
	switch (change.action) {
		case 'edit':
			return client.PUT('/media/items/{id}/aliases/{aliasId}', {
				params,
				body: change.body,
				signal
			});
		case 'delete':
			return client.DELETE('/media/items/{id}/aliases/{aliasId}', { params, signal });
		case 'toggle':
			return client.PUT('/media/items/{id}/aliases/{aliasId}/enabled', {
				params,
				body: { enabled: change.enabled },
				signal
			});
	}
}

export async function changeAlias(
	cache: QueryClient,
	id: string,
	change: AliasChange,
	signal: AbortSignal
) {
	const { data, error } = await request(id, change, signal);
	if (!data) throw new Error(error?.message || 'Could not save alias changes. Try again.');
	if (signal.aborted) return;
	await cache.cancelQueries({ queryKey: libraryKeys.items() });
	if (signal.aborted) return;
	const library = createLibraryCache(cache);
	library.mapItems((item) => (item.id === id ? { ...item, aliases: data.aliases } : item));
	createReleaseCache(cache).remove(id);
	void library.refreshItems();
}
