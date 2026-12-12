import { QueryClient } from '@tanstack/svelte-query';
import { describe, expect, it, vi } from 'vitest';
import { createLibraryCache } from '$lib/features/library/cache';
import { libraryKeys } from '$lib/features/library/queries.svelte';
import { createReleaseCache, releaseKeys } from '$lib/features/releases/cache';
import { releaseSearchQueryVariants } from '../../release-search/releaseSearchQuery';
import { anime, local, provider } from './aliasFixtures';
import { aliasProblem } from './aliases';
import { changeAlias } from './aliasesApi';

const client = vi.hoisted(() => ({ DELETE: vi.fn() }));
vi.mock('$lib/api/client', () => ({ client }));

describe('alias validation', () => {
	it('accepts Unicode letters, numbers and compatibility forms', () => {
		for (const alias of ['星', '㍑', '１２３', '𠀀'.repeat(512)]) {
			expect(aliasProblem({ alias, kind: 'english', language: 'ja' })).toBe('');
		}
		expect(aliasProblem({ alias: ' --- ', kind: 'native' })).toContain('letter or number');
	});

	it('checks limits in code points', () => {
		expect(aliasProblem({ alias: '𠀀'.repeat(513), kind: 'romaji' })).toContain('512');
		expect(aliasProblem({ alias: '星', kind: 'native', language: 'a'.repeat(65) })).toContain('64');
	});
});

describe('alias search preview', () => {
	const item = anime({
		type: 'serie',
		aliases: [provider, { ...local, enabled: false }, { ...local, alias: 'HOSHI' }]
	});

	it('deduplicates enabled aliases and ignores disabled aliases', () => {
		expect(releaseSearchQueryVariants(anime())).toEqual(['The Stars 2026', 'Hoshi', 'Star']);
		expect(releaseSearchQueryVariants(item)).toEqual(['The Stars 2026', 'Hoshi']);
	});

	it('adds the season and episode suffixes to enabled aliases', () => {
		expect(releaseSearchQueryVariants(item, { type: 'season', seasonNumber: 1 })).toEqual([
			'The Stars s1',
			'The Stars S01',
			'Hoshi s1',
			'Hoshi S01'
		]);
		expect(
			releaseSearchQueryVariants(item, { type: 'episode', seasonNumber: 1, episodeNumber: 3 })
		).toEqual(['The Stars s1e3', 'The Stars S01E03', 'Hoshi s1e3', 'Hoshi S01E03']);
		expect(releaseSearchQueryVariants(item, { type: 'episode', episodeNumber: 3 })).toEqual([
			'The Stars 2026',
			'The Stars 3',
			'The Stars - 03',
			'Hoshi 3',
			'Hoshi - 03'
		]);
	});
});

describe('alias cache updates', () => {
	const change = { action: 'delete', id: local.id } as const;

	it('cancels stale library reads, refreshes the changed item and evicts only its release results', async () => {
		const cache = new QueryClient();
		const current = anime();
		const other = anime({ id: 'item-2' });
		const library = createLibraryCache(cache);
		const releases = createReleaseCache(cache);
		const results = { loaded: true, releases: [], errors: [] };
		for (const item of [other, current]) {
			library.upsertItem(item);
			releases.set(item.id, results);
		}
		const stale = cache.prefetchQuery({
			queryKey: libraryKeys.items(),
			queryFn: () => new Promise(() => {})
		});
		client.DELETE.mockResolvedValueOnce({ data: { aliases: [provider] } });
		await changeAlias(cache, current.id, change, new AbortController().signal);
		await stale;
		expect(library.items()).toEqual([{ ...current, aliases: [provider] }, other]);
		expect(cache.getQueryState(libraryKeys.items())?.isInvalidated).toBe(true);
		expect(cache.getQueryData(releaseKeys.results(current.id))).toBeUndefined();
		expect(cache.getQueryData(releaseKeys.results(other.id))).toEqual(results);
		cache.clear();
	});

	it('does not rehydrate a cleared session or lose aliases after a failed request', async () => {
		const cache = new QueryClient();
		const current = anime();
		const library = createLibraryCache(cache);
		library.upsertItem(current);
		const controller = new AbortController();
		client.DELETE.mockResolvedValueOnce({ error: {} });
		await expect(changeAlias(cache, current.id, change, controller.signal)).rejects.toThrow(
			'Could not save'
		);
		expect(library.items()).toEqual([current]);
		client.DELETE.mockResolvedValueOnce({ data: { aliases: [provider] } });
		const pending = changeAlias(cache, current.id, change, controller.signal);
		cache.clear();
		controller.abort();
		await pending;
		expect(cache.getQueryData(libraryKeys.items())).toBeUndefined();
	});
});
