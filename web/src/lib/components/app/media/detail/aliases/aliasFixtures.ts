import type { MediaItem } from '$lib/settings/types';
import type { Alias } from './aliases';

export const provider: Alias = {
	id: 'provider-1',
	alias: 'Hoshi',
	normalizedAlias: 'hoshi',
	kind: 'romaji',
	language: 'ja-Latn',
	providerName: 'anilist',
	source: 'title.romaji',
	local: false,
	enabled: true
};

export const local: Alias = {
	id: 'local-1',
	alias: 'Star',
	normalizedAlias: 'star',
	kind: 'synonym',
	language: 'en',
	source: 'local',
	local: true,
	enabled: true
};

export function anime(overrides: Partial<MediaItem> = {}): MediaItem {
	return {
		id: 'item-1',
		title: 'The Stars',
		type: 'movie',
		year: 2026,
		contentKind: 'anime',
		status: 'downloaded',
		monitored: true,
		monitorMode: 'only_media',
		minimumAvailability: 'released',
		filePaths: [],
		metadataFilePaths: [],
		aliases: [provider, local],
		createdAt: '2026-07-07T10:00:00Z',
		updatedAt: '2026-07-07T10:00:00Z',
		...overrides
	};
}
