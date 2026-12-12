import { mount, unmount } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { catalog } from '../catalog';
import GuidePage from '../../../../routes/style-guide/[[example]]/+page.svelte';
import StyleGuide from '../StyleGuide.svelte';
import '../../../../styles.css';

const target = document.createElement('div');
let instance: ReturnType<typeof mount>;

function show(example = 'buttons') {
	instance = mount(StyleGuide, { target, props: { example } });
}

const button = (name: string) => page.getByRole('button', { name, exact: true });

beforeEach(async () => {
	await page.viewport(1200, 900);
	document.body.append(target);
});

afterEach(async () => {
	await unmount(instance);
	target.remove();
	vi.restoreAllMocks();
});

describe('Style guide', () => {
	it.each(catalog)('mounts $name with a corresponding Svelte source file', async (story) => {
		show(story.id);
		expect(page.getByRole('heading', { name: story.name, level: 1 }).element()).toBeVisible();
		expect(target.querySelector('nav [aria-current="page"]')?.getAttribute('href')).toBe(
			'/style-guide/' + story.id
		);
		expect(await story.source()).toContain('<script lang="ts">');
		expect(target.querySelectorAll('nav a')).toHaveLength(catalog.length);
		expect(target.querySelector('nav input[type="search"]')).toBeTruthy();
	});

	it('searches by component, recovers from no results and hides collapsed navigation from focus', async () => {
		instance = mount(GuidePage, { target });
		const search = page.getByRole('searchbox', { name: 'Search components' });
		await search.fill('SecretInput');
		expect(target.querySelectorAll('nav a')).toHaveLength(1);
		expect(target.querySelector('nav a')?.textContent).toContain('Text fields');
		await search.fill('no-such-component');
		await button('Clear search').click();
		expect(target.querySelectorAll('nav a')).toHaveLength(catalog.length);
		await button('Toggle navigation').click();
		expect(target.querySelector('nav')?.inert).toBe(true);
	});

	it('makes the navigation available on a phone and closes it from the keyboard', async () => {
		await page.viewport(375, 700);
		show();
		await button('Toggle navigation').click();
		await expect.element(page.getByRole('searchbox')).toBeVisible();
		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		expect(target.scrollWidth).toBeLessThanOrEqual(375);
	});

	it('keeps state for code inspection, then resets the controls and sample data', async () => {
		show();
		await button('Outline').click();
		await button('Large').click();
		await button('Add movie').click();
		await page.getByRole('switch', { name: 'Disabled' }).click();
		await expect.element(button('Add movie')).toBeDisabled();
		await button('Code').click();
		const source = page.getByRole('textbox', { name: 'Example code' });
		await expect.element(source).toBeVisible();
		const value = (source.element() as globalThis.HTMLTextAreaElement).value;
		expect(value).toContain('import { Button }');
		const copy = vi.spyOn(window.navigator.clipboard, 'writeText').mockResolvedValue(undefined);
		await button('Copy code').click();
		expect(copy).toHaveBeenCalledWith(value);
		await userEvent.keyboard('{Escape}');
		await expect.element(button('Code')).toHaveFocus();
		expect(target.textContent).toContain('Added 1 movie');
		await button('Reset').click();
		await expect.element(button('Add movie')).toBeEnabled();
		expect(target.textContent).not.toContain('Added 1 movie');
		expect(button('Primary').element().getAttribute('aria-pressed')).toBe('true');
	});

	it('provides a recovery link for unknown examples', () => {
		show('missing');
		expect(
			page.getByRole('link', { name: 'Go to the style guide' }).element().getAttribute('href')
		).toBe('/style-guide');
	});

	it('names all range handles and inputs, including the two endpoints', async () => {
		show('selection');
		const lower = page.getByRole('slider', { name: 'Release year minimum' });
		const upper = page.getByRole('slider', { name: 'Release year maximum' });
		await expect.element(upper).toHaveAttribute('aria-valuenow', '2020');
		await expect
			.element(page.getByRole('slider', { name: 'Minimum rating' }))
			.toHaveAttribute('aria-valuenow', '7');
		expect(lower.element().getBoundingClientRect().height).toBeGreaterThanOrEqual(24);
		lower.element().focus();
		await userEvent.keyboard('{ArrowRight}');
		await expect
			.element(page.getByRole('spinbutton', { name: 'Release year minimum' }))
			.toHaveValue(2001);
		await expect
			.element(page.getByRole('spinbutton', { name: 'Release year maximum' }))
			.toHaveValue(2020);
	});

	it('keeps the form, filter sheet and confirmation in the example', async () => {
		show('dialogs');
		await button('Edit list').click();
		await page.getByRole('textbox', { name: 'List name' }).fill('Local list');
		await button('Save').click();
		expect(target.textContent).toContain('Local list');
		await button('Open filters').click();
		await page.getByRole('switch', { name: 'Available only' }).click();
		await button('Done').click();
		await button('Delete list').click();
		await button('Cancel').click();
		expect(target.textContent).toContain('Local list');
		await button('Delete list').click();
		await button('Delete').click();
		await expect.element(button('Delete list')).toBeDisabled();
		expect(target.textContent).toContain('List deleted');
	});

	it('keeps each swatch name in the copy button and copies a real token', async () => {
		const copy = vi.spyOn(window.navigator.clipboard, 'writeText').mockResolvedValue(undefined);
		show('colors');
		await page.getByRole('button', { name: /Copy --background/ }).click();
		expect(copy).toHaveBeenCalledWith('var(--background)');
		await expect.element(page.getByText('Copied var(--background)')).toBeVisible();
	});

	it('labels and updates every thumb in the quality limits row', async () => {
		show('tables');
		const enterLimit = (field: string, value: string) =>
			page.getByRole('spinbutton', { name: 'UHD ' + field + ' size GiB per hour' }).fill(value);
		await enterLimit('minimum', '1');
		await enterLimit('preferred', '3');
		await enterLimit('maximum', '5');
		await vi.waitFor(() => {
			const bounds = page
				.getByRole('slider')
				.elements()
				.map((handle) => handle.getBoundingClientRect());
			expect(bounds[0].top).toBe(bounds[1].top);
			expect(bounds[1].top).toBe(bounds[2].top);
			expect(bounds[0].right).toBeLessThanOrEqual(bounds[1].left);
			expect(bounds[1].right).toBeLessThanOrEqual(bounds[2].left);
		});
		for (const field of ['minimum', 'preferred', 'maximum']) {
			const slider = page.getByRole('slider', { name: 'UHD size limits ' + field });
			const value = slider.element().getAttribute('aria-valuenow');
			slider.element().focus();
			await userEvent.keyboard('{ArrowRight}');
			expect(slider.element().getAttribute('aria-valuenow')).not.toBe(value);
		}

		await page.getByRole('checkbox', { name: 'Enable all folders' }).click();
		await button('Delete Movies').click();
		await button('Delete').click();
		await expect.element(button('Delete Movies')).not.toBeInTheDocument();
	});

	it('gives error notices a contrasting foreground and dismisses them without navigation', async () => {
		show('notices');
		await button('Show error').click();
		const notice = button('Could not save library settings');
		const style = window.getComputedStyle(notice.element());
		expect(style.color).toBe(window.getComputedStyle(document.body).backgroundColor);
		await notice.click();
		await expect.element(notice).not.toBeInTheDocument();
	});

	it('allows artwork to be replaced with the production fallback', async () => {
		show('media');
		const grid = page.getByRole('status', { name: 'Loading sample posters' }).element();
		expect(grid.querySelectorAll('[data-slot="skeleton"]')).toHaveLength(2);
		expect(grid.parentElement?.scrollHeight).toBe(grid.parentElement?.clientHeight);
		const poster = page.getByRole('article', { name: 'Moon Valley' });
		expect(poster.element().querySelector('img')).not.toBeNull();
		await expect.element(page.getByText('Unreleased')).toBeVisible();
		await page.getByRole('switch', { name: 'Artwork' }).click();
		expect(poster.element().querySelector('img')).toBeNull();
		await button('Scroll right').click();
		await expect.element(button('Scroll left')).toBeEnabled();
		await expect.element(page.getByRole('article', { name: 'Signal' })).toBeVisible();
	});
});
