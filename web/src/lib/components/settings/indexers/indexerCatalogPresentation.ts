import type { IndexerCatalogEntry } from '$lib/settings/types';

export function protocolBadgeClass(protocol: string) {
	return protocol === 'usenet'
		? 'uppercase border-info/50 bg-info/10 text-info'
		: 'uppercase border-success/50 bg-success/10 text-success';
}

export function privacyBadgeClass(privacy: string) {
	if (privacy === 'public') {
		return 'uppercase border-success/50 bg-success/10 text-success';
	}
	if (privacy === 'semiPrivate' || privacy === 'semi-private') {
		return 'uppercase border-warning/50 bg-warning/10 text-warning';
	}
	return 'uppercase border-danger/50 bg-danger/10 text-danger';
}

export function categoryBadges(
	entry: IndexerCatalogEntry,
	flatten: (categories: Category[]) => Category[]
) {
	return flatten(entry.capabilities.categories).slice(0, 4);
}

type Category = IndexerCatalogEntry['capabilities']['categories'][number];
