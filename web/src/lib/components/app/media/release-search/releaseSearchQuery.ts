import type { MediaItem } from '$lib/settings/types';

export type ReleaseSearchContext =
	| { type: 'title' }
	| { type: 'season'; seasonNumber: number }
	| { type: 'episode'; seasonNumber?: number; episodeNumber?: number };

export function releaseSearchQuery(
	item: MediaItem,
	context: ReleaseSearchContext = { type: 'title' }
) {
	const title = item.title.trim();
	if (item.type === 'movie') return [title, item.year].filter(Boolean).join(' ');
	if (context.type === 'season') return `${title} s${context.seasonNumber}`;
	if (
		context.type === 'episode' &&
		context.seasonNumber !== undefined &&
		context.episodeNumber !== undefined
	) {
		return `${title} s${context.seasonNumber}e${context.episodeNumber}`;
	}
	return [title, item.year].filter(Boolean).join(' ');
}

export function releaseSearchQueryVariants(
	item: MediaItem,
	requested: ReleaseSearchContext = { type: 'title' }
) {
	// Send the library coordinates to identify the episode. Preview the actual
	// indexer queries with the server's resolved representation.
	const context = previewContext(item, requested);
	const aliases = (item.aliases ?? []).filter((row) => row.enabled).map((row) => row.alias.trim());
	const variants: string[] = [];
	const addVariant = (value: string) => {
		value = value.trim();
		if (!value || variants.some((variant) => variant.toLowerCase() === value.toLowerCase())) return;
		variants.push(value);
	};

	if (context === requested || context.type !== 'episode' || context.seasonNumber !== undefined) {
		addVariant(releaseSearchQuery(item, context));
	}
	if (item.type === 'movie' || context.type === 'title') {
		aliases.forEach(addVariant);
		return variants;
	}
	for (const title of [item.title.trim(), ...aliases]) {
		const { seasonNumber } = context;
		if (context.type === 'season') {
			addVariant(`${title} s${seasonNumber}`);
			addVariant(`${title} S${padded(context.seasonNumber, 2)}`);
		} else if (context.episodeNumber !== undefined) {
			const episode = context.episodeNumber;
			if (seasonNumber === undefined) {
				addVariant(`${title} ${episode}`);
				addVariant(`${title} - ${padded(episode, 2)}`);
			} else {
				addVariant(`${title} s${seasonNumber}e${episode}`);
				addVariant(`${title} S${padded(seasonNumber, 2)}E${padded(episode, 2)}`);
			}
		}
	}
	return variants;
}

function previewContext(item: MediaItem, context: ReleaseSearchContext): ReleaseSearchContext {
	if (
		context.type !== 'episode' ||
		item.numberingStrategy !== 'manual' ||
		item.contentKind !== 'anime' ||
		item.type !== 'serie'
	)
		return context;
	const season = item.seasons?.find((row) => row.seasonNumber === context.seasonNumber);
	const episode = season?.episodes?.find((row) => row.episodeNumber === context.episodeNumber);
	const value = item.effectiveEpisodeNumbers?.find(
		(row) => row.episodeId === episode?.id && row.seasonId === season?.id
	);
	if (!value) return context;
	return {
		type: 'episode',
		seasonNumber: value.seasonNumber,
		episodeNumber: value.absoluteNumber ?? value.episodeNumber
	};
}

function padded(value: number, width: number) {
	return String(value).padStart(width, '0');
}
