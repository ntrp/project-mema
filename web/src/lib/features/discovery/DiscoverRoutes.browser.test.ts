import { mount, unmount, type Component } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import RenderWithTooltip from '$lib/components/rendered/RenderWithTooltip.svelte';
import DiscoverMovies from './DiscoverMoviesRoute.svelte';
import DiscoverSeries from './DiscoverSeriesRoute.svelte';
import '../../../styles.css';

const mocks = vi.hoisted(() => {
	const fetchNextPage = vi.fn();
	return {
		goto: vi.fn(),
		fetchNextPage,
		facet: vi.fn((_kind: string, _name: string, query: () => string) => ({
			get data() {
				return [{ id: '1', name: query() }];
			}
		})),
		search: vi.fn((query: () => object) => ({
			params: query(),
			data: { pages: [{ results: [] }] },
			hasNextPage: true,
			fetchNextPage
		}))
	};
});
vi.mock('$app/navigation', () => ({ goto: mocks.goto }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://localhost/?sort=popularity.asc') } }));
vi.mock('$lib/features/app/appShellContext', () => ({
	getAppShellContext: () => ({ discoverBlacklist: [] })
}));
vi.mock('$lib/features/library/queries.svelte', () => ({
	createMediaItemsQuery: () => ({ data: [] })
}));
vi.mock('./search/queries.svelte', () => ({
	createDiscoverFacetQuery: mocks.facet,
	createMovieSearchQuery: mocks.search,
	createSeriesSearchQuery: mocks.search
}));

const target = document.createElement('div');
let instance: ReturnType<typeof mount>;

afterEach(async () => {
	await unmount(instance);
	target.remove();
	vi.clearAllMocks();
});

describe('Discovery routes', () => {
	it.each([
		['movies', DiscoverMovies],
		['series', DiscoverSeries]
	] as const)('connects %s sorting, filters and pagination to the route', async (kind, Route) => {
		document.body.append(target);
		instance = mount(RenderWithTooltip, {
			target,
			props: { component: Route as unknown as Component<Record<string, unknown>> }
		});
		expect(mocks.search.mock.results[0].value.params).toMatchObject({ sort: 'popularity.asc' });
		await vi.waitFor(() => expect(mocks.fetchNextPage).toHaveBeenCalled());
		const navigation = { replaceState: true, noScroll: true, keepFocus: true };
		await page.getByRole('button', { name: 'Sort descending' }).click();
		expect(mocks.goto).toHaveBeenCalledWith(`/discover/${kind}?minVoteCount=10`, navigation);
		await page.getByRole('button', { name: 'Filters' }).click();
		for (const [name, facet] of [
			['Studio', 'studios'],
			['Genres', 'genres'],
			['Keywords', 'keywords']
		]) {
			const field = page.getByRole('textbox', { name, exact: true });
			const term = `Sample ${name}`;
			await field.fill(term);
			expect(mocks.facet).toHaveBeenCalledWith(kind, facet, expect.any(Function));
			await expect.element(page.getByRole('button', { name: `Include ${term}` })).toBeVisible();
			await userEvent.keyboard('{Enter}');
			expect(mocks.goto).toHaveBeenLastCalledWith(
				`/discover/${kind}?sort=popularity.asc&${facet}=Sample+${name}&minVoteCount=10`,
				navigation
			);
		}
		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByRole('button', { name: 'Filters' })).toHaveFocus();
	});
});
