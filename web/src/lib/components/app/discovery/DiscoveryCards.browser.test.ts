import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import MediaSearchPanel from './MediaSearchPanel.svelte';
import DiscoverSectionArea from './DiscoverSectionArea.svelte';
import DiscoverBlacklistArea from './DiscoverBlacklistArea.svelte';
import FacetAutocomplete from './filters/FacetAutocomplete.svelte';

const hidden = {
	id: 'hidden',
	title: 'The Crossing',
	type: 'movie' as const,
	createdAt: '2026-03-16T00:00:00Z'
};
const visible = {
	title: 'Orbit',
	type: 'movie' as const,
	externalProvider: 'tmdb',
	externalId: '458'
};
const section = {
	id: 'popular',
	title: 'Popular',
	providerName: 'TMDb',
	mediaType: 'movie' as const,
	results: [hidden, visible]
};
const props = {
	loading: false,
	mediaItems: [],
	blacklist: [hidden],
	canManage: true,
	actionLabel: 'Add',
	onAdd: vi.fn(),
	onBlacklist: vi.fn()
};
const button = (name: string) => page.getByRole('button', { name, exact: true });

describe('Discovery cards', () => {
	it('filters hidden cards and links to the full section', async () => {
		mountAction(MediaSearchPanel, { ...props, sections: [section] });
		await expect.element(button('Add — The Crossing')).not.toBeInTheDocument();
		await expect.element(button('Add — Orbit')).toBeInTheDocument();
		await expect
			.element(page.getByRole('link', { name: 'Open all Popular' }))
			.toHaveAttribute('href', '/discover/popular');
	});
	it('uses the same filtering and asks for more results when the section is short', async () => {
		const onLoadMore = vi.fn();
		mountAction(DiscoverSectionArea, { ...props, section, onLoadMore });
		await expect.element(button('Add — The Crossing')).not.toBeInTheDocument();
		await button('Add — Orbit').click();
		expect(props.onAdd).toHaveBeenCalledWith(visible);
		expect(onLoadMore).toHaveBeenCalled();
	});
	it('gives loading cards one status and no actions', async () => {
		mountAction(DiscoverSectionArea, { ...props, section, loading: true, onLoadMore: vi.fn() });
		await expect.element(page.getByRole('status', { name: 'Loading section' })).toBeInTheDocument();
		await expect.element(button('Add — Orbit')).not.toBeInTheDocument();
	});
	it('restores the original item through a confirmation', async () => {
		const onRemove = vi.fn();
		mountAction(DiscoverBlacklistArea, { items: [hidden], loading: false, onRemove });
		await button('Remove The Crossing from blacklist').click();
		expect(onRemove).not.toHaveBeenCalled();
		await button('Remove').click();
		expect(onRemove).toHaveBeenCalledWith(hidden);
	});
	it('moves an included facet into the excluded set and returns focus to the input', async () => {
		const onChange = vi.fn();
		mountAction(FacetAutocomplete, {
			id: 'keywords',
			label: 'Keywords',
			values: ['Orbit'],
			excludedValues: [],
			placeholder: 'Enter a term',
			options: [],
			onQuery: vi.fn(),
			onChange
		});
		await button('Exclude Orbit').click();
		expect(onChange).toHaveBeenCalledWith([], ['Orbit']);
		await expect.element(page.getByRole('textbox', { name: 'Keywords' })).toHaveFocus();
	});
});
