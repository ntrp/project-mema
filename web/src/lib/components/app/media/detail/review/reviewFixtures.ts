import type { Review, Source } from './review';
import { local, provider } from '../aliases/aliasFixtures';

export const primary: Source = {
	providerName: 'tmdb',
	externalId: '51',
	mappingId: 'mapping-1',
	value: 'The Stars',
	selected: true,
	selectable: true
};

export const alternative: Source = {
	providerName: 'anilist',
	externalId: '22',
	mappingId: 'mapping-2',
	value: 'Hoshi',
	selected: false,
	selectable: true
};

export function comparison(overrides: Partial<Review> = {}): Review {
	return {
		fields: [
			{
				field: 'canonical',
				label: 'Primary mapping',
				conflict: false,
				effectiveValue: 'TMDb #51',
				values: [
					{ ...primary, value: '51' },
					{ ...alternative, value: '22' }
				]
			},
			{
				field: 'title',
				label: 'Title',
				conflict: true,
				effectiveValue: primary.value,
				values: [primary, alternative]
			},
			{
				field: 'aliases',
				label: 'Romaji',
				conflict: false,
				values: [{ ...alternative, selectable: false }]
			}
		],
		episodes: [
			{
				field: 'numbering',
				episodeId: 'episode-1',
				label: 'S01E02 · Arrival',
				effectiveValue: 'S01E02',
				conflict: true,
				values: [
					{ ...primary, value: 'S01E02', selectable: false },
					{ ...alternative, value: 'S01E03', selectable: false }
				]
			}
		],
		aliases: [{ ...provider, enabled: false }, local],
		numberingStrategy: 'tmdb_season_episode',
		...overrides
	};
}
