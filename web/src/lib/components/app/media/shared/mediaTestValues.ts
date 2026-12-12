import type { MediaItem, ReleaseCandidate } from '$lib/settings/types';

export const series: MediaItem = {
	id: 'media-1',
	title: 'The Crossing',
	type: 'serie',
	status: 'downloaded',
	monitored: false,
	monitorMode: 'none',
	minimumAvailability: 'released',
	seasons: [{ name: 'Season 1', seasonNumber: 1, episodes: [{ name: 'Pilot', episodeNumber: 1 }] }],
	filePaths: ['/series/The.Crossing.S01E01.mkv'],
	metadataFilePaths: [],
	createdAt: '',
	updatedAt: ''
};

export const candidate: ReleaseCandidate = {
	id: 'release-1',
	title: 'The.Crossing.S01E01',
	indexerName: 'Local',
	indexerProtocol: 'torrent',
	sizeBytes: 100000,
	sources: [],
	match: {
		severity: 'warning',
		details: ['Unexpected audio language'],
		qualityId: 'hd',
		quality: 'WEB-DL',
		score: 75,
		scoreContributors: [],
		languages: ['Japanese'],
		matchedMedia: series.title,
		customFormatScore: 5,
		customFormatContributors: [{ label: 'Surround', score: 5 }],
		languageContributors: [],
		rankContributors: [],
		parsed: {
			release: {
				releaseTitle: 'The.Crossing.S01E01',
				movieTitle: '',
				seriesTitle: series.title,
				year: '2026',
				seasonNumber: 1,
				episodeNumber: 1,
				seasonPack: false,
				edition: '',
				releaseGroup: 'Local',
				releaseHash: ''
			},
			quality: {
				qualityId: 'hd',
				quality: 'WEB-DL',
				source: 'Web',
				resolution: '1080p',
				videoCodec: 'h264',
				audioCodec: 'aac',
				audioChannels: '6',
				version: '1',
				proper: false,
				repack: false,
				real: false
			},
			languages: ['Japanese'],
			details: { releaseType: 'episode', customFormatNames: ['Surround'], matchedSpecCount: 1 }
		}
	}
};
