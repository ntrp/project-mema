import type { DiscoverFacet } from '$lib/features/discovery/search/queries.svelte';
import type { DiscoverMovieFacetOption } from '$lib/settings/types';
import type { DiscoverMovieFilters } from '../movies/discoverMovieFilters';
import type { DiscoverSeriesFilters } from '../series/discoverSeriesFilters';

type FacetResults = { data?: DiscoverMovieFacetOption[]; isFetching?: boolean };

export interface DiscoverControls<T extends DiscoverMovieFilters> {
	filters: T;
	facets: Record<DiscoverFacet, FacetResults>;
	onChange: (_filters: T) => void;
	onQuery: (_facet: DiscoverFacet, _query: string) => void;
}

export function isSeries(filters: DiscoverMovieFilters): filters is DiscoverSeriesFilters {
	return 'status' in filters;
}
