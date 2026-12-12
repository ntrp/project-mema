import { describe, it, expect } from 'vitest';
import {
	releaseSearchQuery,
	releaseSearchQueryVariants
} from '../../release-search/releaseSearchQuery';
import { formatNumber, episodeNumbers, effectiveSource, overrideProblem } from './episodeNumbers';
import { series, season, ids, library } from './numberFixtures';

describe('anime numbering', () => {
	it('exposes controls only for known episodes of anime series', () => {
		expect(episodeNumbers(series({ contentKind: 'standard' }))).toBeUndefined();
		expect(episodeNumbers(series({ type: 'movie' }))).toBeUndefined();
		const lookup = episodeNumbers(series());
		expect(lookup?.({ ...season, id: undefined }, season.episodes[0])).toBeUndefined();
		expect(lookup?.(season, { ...season.episodes[0], id: undefined })).toBeUndefined();
		const record = lookup?.(season, season.episodes[0]);
		expect(record?.path).toEqual({ id: 'item-1', ...ids });
		expect(record?.label).toBe('S00E01');
		expect(record?.providers).toHaveLength(1);
		expect(effectiveSource(record?.effective)).toBe('AniDB');
		expect(effectiveSource()).toBe('Library');
		expect(effectiveSource({ ...ids, source: 'provider' })).toBe('Provider');
		expect(formatNumber({})).toBe('Unavailable');
	});

	it('requires exactly one whole positive episode or absolute number and permits season zero', () => {
		for (const body of [
			{},
			{ seasonNumber: 1 },
			{ episodeNumber: 2 },
			{ seasonNumber: -1, episodeNumber: 1 },
			{ seasonNumber: 1, episodeNumber: 0 },
			{ ...library, episodeNumber: 1.5 },
			{ ...library, absoluteNumber: 1 },
			{ ...library, seasonNumber: 10000 },
			{ absoluteNumber: 0 },
			{ absoluteNumber: 100000 },
			{ absoluteNumber: Infinity },
			{ absoluteNumber: 2, note: '😀'.repeat(501) }
		]) {
			expect(overrideProblem(body)).not.toBe('');
		}
		for (const body of [
			library,
			{ seasonNumber: 9999, episodeNumber: 99999 },
			{ absoluteNumber: 99999, note: '😀'.repeat(500) }
		])
			expect(overrideProblem(body)).toBe('');
	});

	it('uses the original library request with effective query previews for local numbers and fallback', () => {
		const context = { ...library, type: 'episode' } as const;
		const item = series();
		expect(releaseSearchQuery(item, context)).toBe('The Stars s0e1');
		expect(releaseSearchQueryVariants(item, context)).toEqual([
			'The Stars 29',
			'The Stars - 29',
			'Hoshi 29',
			'Hoshi - 29',
			'Star 29',
			'Star - 29'
		]);
		item.effectiveEpisodeNumbers = [{ ...ids, source: 'local', seasonNumber: 2, episodeNumber: 4 }];
		expect(releaseSearchQuery(item, context)).toBe('The Stars s0e1');
		expect(releaseSearchQueryVariants(item, context)).toContain('The Stars S02E04');
		expect(releaseSearchQueryVariants(item, { ...context, episodeNumber: 2 })).toContain(
			'The Stars S00E02'
		);
		item.numberingStrategy = 'tvdb_season_episode';
		expect(releaseSearchQueryVariants(item, context)).toContain('The Stars S00E01');
	});
});
