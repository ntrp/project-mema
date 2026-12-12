import type { MediaSearchResult } from '$lib/settings/types';

type MediaIdentity = Pick<
	MediaSearchResult,
	'title' | 'year' | 'type' | 'externalProvider' | 'externalId'
>;

function externalKey(item: MediaIdentity) {
	if (!item.externalProvider || !item.externalId) return undefined;
	return `${item.type}:${item.externalProvider.trim().toLowerCase()}:${item.externalId.trim().toLowerCase()}`;
}

function titleKey(item: MediaIdentity) {
	return `${item.type}:${item.title.trim().toLowerCase()}:${item.year ?? ''}`;
}

export function mediaMembership(items: MediaIdentity[]) {
	const externalKeys = new Set(items.map(externalKey).filter(Boolean));
	const titleKeys = new Set(items.map(titleKey));
	return (result: MediaIdentity) => {
		const key = externalKey(result);
		return Boolean(key && externalKeys.has(key)) || titleKeys.has(titleKey(result));
	};
}

export function discoveryResultKey(result: MediaSearchResult) {
	return `${result.type}:${result.externalProvider ?? ''}:${result.externalId ?? ''}:${result.title}:${result.year ?? ''}`;
}
