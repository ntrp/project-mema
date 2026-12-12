import type { components } from '$lib/api/generated/schema';
import type { MediaItem, MediaMetadataSeason, MediaMetadataEpisode } from '$lib/settings/types';
import { mediaRatingProvider } from '../../detail/mediaDetail';

export type NumberInput = components['schemas']['EpisodeNumberOverrideInput'];
type ProviderNumber = components['schemas']['MediaEpisodeNumbering'];
type Effective = components['schemas']['EffectiveEpisodeNumber'];

export function formatNumber(number: NumberInput) {
	if (number.absoluteNumber !== undefined) return `Absolute ${number.absoluteNumber}`;
	if (number.seasonNumber === undefined || number.episodeNumber === undefined) return 'Unavailable';
	return `S${String(number.seasonNumber).padStart(2, '0')}E${String(number.episodeNumber).padStart(2, '0')}`;
}

export function effectiveSource(number?: Effective) {
	if (number?.source === 'local') return 'Local override';
	if (number?.source === 'provider')
		return number.providerName ? mediaRatingProvider(number.providerName) : 'Provider';
	return 'Library';
}

export function episodeNumbers(item: MediaItem) {
	if (item.type !== 'serie' || item.contentKind !== 'anime') return;
	const effective = new Map(item.effectiveEpisodeNumbers?.map((n) => [n.episodeId, n]));
	const local = new Map(item.episodeNumberOverrides?.map((n) => [n.episodeId, n]));
	const providers = new Map<string, ProviderNumber[]>();
	for (const fact of item.episodeNumbering ?? []) {
		const values = providers.get(fact.episodeId) ?? [];
		values.push(fact);
		providers.set(fact.episodeId, values);
	}
	return (season: MediaMetadataSeason, episode: MediaMetadataEpisode) => {
		if (!season.id || !episode.id) return;
		const library = { seasonNumber: season.seasonNumber, episodeNumber: episode.episodeNumber };
		return {
			path: { id: item.id, seasonId: season.id, episodeId: episode.id },
			library,
			label: formatNumber(library),
			effective: effective.get(episode.id),
			local: local.get(episode.id),
			providers: providers.get(episode.id) ?? [],
			manual: item.numberingStrategy === 'manual'
		};
	};
}
export type EpisodeNumbers = NonNullable<
	ReturnType<NonNullable<ReturnType<typeof episodeNumbers>>>
>;

export function overrideProblem(input: NumberInput) {
	const valid = (n: number | undefined, min: number, max: number) =>
		n !== undefined && Number.isInteger(n) && n >= min && n <= max;
	if (input.absoluteNumber !== undefined) {
		if (input.seasonNumber !== undefined || input.episodeNumber !== undefined)
			return 'Use one numbering format.';
		if (!valid(input.absoluteNumber, 1, 99999)) return 'Enter an absolute episode from 1 to 99999.';
	} else {
		if (!valid(input.seasonNumber, 0, 9999)) return 'Enter a season from 0 to 9999.';
		if (!valid(input.episodeNumber, 1, 99999)) return 'Enter an episode from 1 to 99999.';
	}
	if (Array.from(input.note ?? '').length > 500) return 'Use at most 500 characters for the note.';
	return '';
}
