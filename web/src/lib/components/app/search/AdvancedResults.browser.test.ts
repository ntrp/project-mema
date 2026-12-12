import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { metadataProvider } from '$lib/components/rendered/appShellTestValues';
import AdvancedSearchArea from './AdvancedSearchArea.svelte';

describe('Advanced search', () => {
	it('keeps result actions separate from the detail link and labels person links', async () => {
		const onAdd = vi.fn();
		const film = {
			title: 'Orbit',
			type: 'movie' as const,
			externalProvider: 'tmdb',
			externalId: '7',
			overview: 'In space'
		};
		mountAction(AdvancedSearchArea, {
			initialQuery: 'Orbit',
			metadataProviders: [],
			groups: [
				{
					sourceName: 'TMDb',
					sourceType: 'provider',
					results: [film],
					people: [
						{ name: 'Ada Lane', externalProvider: 'tmdb', externalId: '3', knownFor: ['Orbit'] }
					]
				}
			],
			searching: false,
			actionLabel: 'Add',
			onSearch: vi.fn(),
			onAdd
		});
		await expect
			.element(page.getByRole('link', { name: 'Orbit' }))
			.toHaveAttribute('href', '/media/tmdb/movie/7');
		await expect
			.element(page.getByRole('link', { name: 'View person Ada Lane' }))
			.toHaveAttribute('href', '/people/tmdb/3');
		await page.getByRole('button', { name: 'Add — Orbit' }).click();
		expect(onAdd).toHaveBeenCalledWith(film);
	});
	it('uses named fields and announces empty results after a search', async () => {
		const onSearch = vi.fn();
		const provider = metadataProvider({ id: 'local', name: 'Local' });
		mountAction(AdvancedSearchArea, {
			initialQuery: '',
			metadataProviders: [provider],
			groups: [],
			searching: false,
			actionLabel: 'Add',
			onSearch,
			onAdd: vi.fn()
		});
		const field = page.getByRole('textbox', { name: 'Title or person name' });
		await expect.element(page.getByRole('heading', { name: 'No results' })).not.toBeInTheDocument();
		await field.fill('Ada');
		await page.getByRole('button', { name: 'Search in' }).click();
		await page.getByRole('option', { name: 'People' }).click();
		await expect.element(page.getByRole('textbox', { name: 'Year' })).toBeDisabled();
		field.element().focus();
		await userEvent.keyboard('{Enter}');
		expect(onSearch).toHaveBeenCalledWith(
			expect.objectContaining({ includePeople: true, includeMedia: false, providerIds: ['local'] })
		);
		await expect.element(page.getByRole('heading', { name: 'No results' })).toBeVisible();
	});
});
