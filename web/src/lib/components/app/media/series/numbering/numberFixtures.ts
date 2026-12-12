import type { MediaItem } from '$lib/settings/types';
import { anime } from '../../detail/aliases/aliasFixtures';

export const ids = { seasonId: 'specials', episodeId: 'ova' };
export const provider = {
	...ids,
	id: 'source',
	providerName: 'anidb',
	numberingScheme: 'absolute',
	absoluteNumber: 29
} as const;
export const library = { seasonNumber: 0, episodeNumber: 1 };
export const season = {
	id: ids.seasonId,
	seasonNumber: 0,
	name: 'Specials',
	episodes: [{ id: ids.episodeId, episodeNumber: 1, name: 'The OVA' }]
};

export function series(options: Partial<MediaItem> = {}) {
	return anime({
		type: 'serie',
		seasons: [season],
		numberingStrategy: 'manual',
		episodeNumbering: [provider],
		effectiveEpisodeNumbers: [
			{ ...ids, source: 'provider', providerName: 'anidb', absoluteNumber: provider.absoluteNumber }
		],
		...options
	});
}
