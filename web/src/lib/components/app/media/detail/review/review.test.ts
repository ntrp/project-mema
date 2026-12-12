import { QueryClient } from '@tanstack/svelte-query';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { libraryKeys } from '$lib/features/library/queries.svelte';
import { releaseKeys } from '$lib/features/releases/cache';
import { alternative, comparison, primary } from './reviewFixtures';
import { selectSource, sourceChoice, sourceName } from './review';

const client = vi.hoisted(() => ({ PUT: vi.fn() }));
vi.mock('$lib/api/client', () => ({ client }));

afterEach(() => vi.resetAllMocks());

describe('provider source selection', () => {
	it('uses the returned comparison, refreshes the library and expires only the matching release cache', async () => {
		const cache = new QueryClient();
		const item = 'movie';
		cache.setQueryData(libraryKeys.items(), { items: [] });
		cache.setQueryData(releaseKeys.results(item), { loaded: true });
		cache.setQueryData(releaseKeys.results('other'), { loaded: true });
		const data = comparison();
		client.PUT.mockResolvedValueOnce({ data });
		await selectSource(cache, item, { field: 'title', mappingId: primary.mappingId });
		expect(cache.getQueryData(['provider-review', item])).toEqual(data);
		expect(cache.getQueryState(libraryKeys.items())?.isInvalidated).toBe(true);
		expect(cache.getQueryData(releaseKeys.results(item))).toBeUndefined();
		expect(cache.getQueryData(releaseKeys.results('other'))).toEqual({ loaded: true });
		cache.clear();
	});

	it('offers stored sources for every supported identity field', () => {
		for (const field of [
			'title',
			'canonical',
			'year',
			'releaseDate',
			'firstAirDate',
			'posterPath',
			'backdropPath'
		]) {
			const row = { ...comparison().fields[0], field };
			expect(sourceChoice(row, alternative)).toEqual({ field, mappingId: alternative.mappingId });
		}
	});

	it('never offers payload edits, mismatched sources, or the current explicit choice', () => {
		const row = { ...comparison().fields[1], selectedMappingId: primary.mappingId };
		expect(sourceChoice(row, primary)).toBeUndefined();
		expect(sourceChoice(row, { ...alternative, selectable: false })).toBeUndefined();
		expect(sourceChoice(row, { ...alternative, mappingId: undefined })).toBeUndefined();
		for (const field of ['aliases', 'numbering', 'numberingStrategy', 'raw']) {
			expect(sourceChoice({ ...row, field }, alternative)).toBeUndefined();
		}
		expect(sourceName({ ...alternative, externalId: '' })).toBe('AniList');
	});
});
