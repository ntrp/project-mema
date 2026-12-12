import { mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import type { MediaSearchGroup } from '$lib/settings/types';
import AppNavSearch from './AppNavSearch.svelte';

const groups: MediaSearchGroup[] = [
	{
		sourceType: 'library',
		sourceName: 'Library',
		results: [{ id: 'one', title: 'Solar', type: 'movie', year: 2025, overview: 'A new star.' }]
	},
	{
		sourceType: 'provider',
		sourceName: 'Catalog',
		results: [
			{ title: 'Solar', type: 'movie', year: 2025, externalId: 'two', externalProvider: 'catalog' }
		]
	}
];

const target = document.createElement('div');
let instance: ReturnType<typeof mount>;

function renderSearch(results = groups, loading = false) {
	document.body.append(target);
	const actions = { onSearch: vi.fn(), onSelect: vi.fn(), onAdvancedSearch: vi.fn() };
	instance = mount(AppNavSearch, {
		target,
		props: {
			searchQuery: '',
			groups: results,
			loading,
			...actions
		}
	});
	const input = page.getByRole('combobox', { name: 'Search' });
	return { input, ...actions };
}

afterEach(async () => {
	await unmount(instance);
	target.remove();
});

describe('app search', () => {
	it('keeps focus in the combobox and distinguishes same-title results across providers', async () => {
		const { input, onSearch, onSelect, onAdvancedSearch } = renderSearch();
		await input.fill(' so ');
		expect(onSearch).toHaveBeenLastCalledWith('so');
		const field = input.element();
		const list = page.getByRole('listbox', { name: 'Search suggestions' });
		expect(field.getAttribute('aria-controls')).toBe(list.element().id);
		expect(field.getAttribute('aria-expanded')).toBe('true');
		expect(page.getByRole('status').element().textContent).toContain('2 matches');
		const library = list.getByRole('group', { name: 'Library' }).getByRole('option');
		const catalog = list.getByRole('group', { name: 'Catalog' }).getByRole('option');
		await userEvent.keyboard('{ArrowDown}');
		expect(field.getAttribute('aria-activedescendant')).toBe(library.element().id);
		await userEvent.keyboard('{ArrowDown}');
		expect(field.getAttribute('aria-activedescendant')).toBe(catalog.element().id);
		expect(catalog.element().getAttribute('aria-selected')).toBe('true');
		expect(library.element().getAttribute('aria-selected')).toBe('false');
		expect(document.activeElement).toBe(field);
		await userEvent.keyboard('{Enter}');
		expect(onSelect).toHaveBeenCalledWith(groups[1].results[0]);
		expect(onAdvancedSearch).not.toHaveBeenCalled();
		expect(field.getAttribute('aria-expanded')).toBe('false');
		expect(field.hasAttribute('aria-activedescendant')).toBe(false);
	});

	it('reopens after Escape and invokes the same advanced action by keyboard and pointer', async () => {
		const { input, onSelect, onAdvancedSearch } = renderSearch();
		await input.fill('Sun');
		await userEvent.keyboard('{ArrowDown}{Escape}');
		expect(input.element().getAttribute('aria-expanded')).toBe('false');
		await userEvent.keyboard('s{ArrowUp}');
		const advanced = page.getByRole('option', { name: 'Advanced search' });
		expect(advanced.element().getAttribute('aria-selected')).toBe('true');
		await userEvent.keyboard('{Enter}');
		expect(onAdvancedSearch).toHaveBeenLastCalledWith('Suns');
		await input.click();
		await advanced.click();
		expect(onAdvancedSearch).toHaveBeenCalledTimes(2);
		expect(onSelect).not.toHaveBeenCalled();
		expect(document.activeElement).toBe(input.element());
	});

	it('clears stale choices on edit, ignores IME commits and closes immediately on Tab', async () => {
		const { input, onSelect, onAdvancedSearch } = renderSearch();
		await input.fill('S');
		expect(input.element().getAttribute('aria-expanded')).toBe('false');
		await userEvent.keyboard('o{ArrowDown}l');
		expect(input.element().hasAttribute('aria-activedescendant')).toBe(false);
		input
			.element()
			.dispatchEvent(
				new KeyboardEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true })
			);
		expect(onAdvancedSearch).not.toHaveBeenCalled();
		await userEvent.keyboard('{Enter}');
		expect(onAdvancedSearch).toHaveBeenCalledWith('Sol');
		await input.click();
		await userEvent.keyboard('{ArrowDown}{Tab}');
		expect(input.element().getAttribute('aria-expanded')).toBe('false');
		expect(onSelect).not.toHaveBeenCalled();
	});

	it('commits a pointer choice without a blur timeout', async () => {
		const { input, onSelect } = renderSearch();
		await input.fill('Sol');
		await page.getByRole('group', { name: 'Library' }).getByRole('option').click();
		expect(onSelect).toHaveBeenCalledWith(groups[0].results[0]);
		expect(input.element().getAttribute('aria-expanded')).toBe('false');
	});

	it.each([true, false])(
		'keeps advanced search available with loading=%s and zero matches',
		async (loading) => {
			const { input, onAdvancedSearch } = renderSearch([], loading);
			await input.fill('None');
			expect(page.getByRole('status').element().textContent).toContain(
				loading ? 'Searching' : 'No matches'
			);
			await userEvent.keyboard('{ArrowDown}{Enter}');
			expect(onAdvancedSearch).toHaveBeenCalledWith('None');
		}
	);
});
