import { mount, unmount, type Component } from 'svelte';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import RenderWithTooltip from '$lib/components/rendered/RenderWithTooltip.svelte';
import Discovery from '../examples/patterns/discovery.svelte';
import '../../../../styles.css';

const target = document.createElement('div');
let instance: ReturnType<typeof mount>;

beforeEach(() => {
	document.body.append(target);
	instance = mount(RenderWithTooltip, {
		target,
		props: { component: Discovery as unknown as Component<Record<string, unknown>> }
	});
});
afterEach(async () => {
	await unmount(instance);
	target.remove();
});

const button = (name: string) => page.getByRole('button', { name, exact: true });

describe('Discovery controls', () => {
	it.each(['Movie', 'Series'])(
		'uses keyboard sort, choices and reset for %s filters',
		async (kind) => {
			const series = kind === 'Series';
			if (series) await page.getByRole('switch', { name: 'Series mode' }).click();
			const dateSort = series ? 'First air date' : 'Release date';
			const sort = page.getByRole('button', { name: /^Sort by/ });
			sort.element().focus();
			await userEvent.keyboard('{Enter}{ArrowDown}{Enter}');
			await expect.element(sort).toHaveAccessibleName(`Sort by ${dateSort}, descending`);
			await button('Sort ascending').click();
			await expect.element(sort).toHaveAccessibleName(`Sort by ${dateSort}, ascending`);
			const filters = page.getByRole('button', { name: /^Filters/ });
			filters.element().focus();
			await userEvent.keyboard('{Enter}');
			const sheet = page.getByRole('dialog', { name: `${kind} filters` });
			await expect.element(sheet).toBeVisible();
			expect(sheet.element().textContent).toContain(series ? 'First air from' : 'Release from');
			const fields = [
				['Original language', 'German'],
				['Content rating', 'PG-13']
			];
			if (series) fields.push(['Status', 'Ended']);
			else await expect.element(button('Status')).not.toBeInTheDocument();
			for (const [label, option] of fields) {
				await button(label).click();
				await page.getByRole('menuitemcheckbox', { name: option, exact: true }).click();
				await userEvent.keyboard('{Escape}');
				await expect.element(button(label)).toHaveTextContent(option);
			}
			await button('Reset').click();
			await expect.element(button('Original language')).toHaveTextContent('Select languages');
			await expect.element(button('Content rating')).toHaveTextContent('Select ratings');
			if (series) await expect.element(button('Status')).toHaveTextContent('Select status');
			await userEvent.keyboard('{Escape}');
			await expect.element(button('Filters')).toHaveFocus();
			await expect.element(sort).toHaveAccessibleName(`Sort by ${dateSort}, ascending`);
		}
	);
	it('offers local suggestions, adds and removes excluded genres, and clears unfinished search on reset', async () => {
		await page.getByRole('button', { name: /^Filters/ }).click();
		const genres = page.getByRole('textbox', { name: 'Genres' });
		await genres.fill('Comedy');
		await userEvent.keyboard('{Enter}');
		await expect.element(button('Remove Comedy')).toBeVisible();
		await expect.element(genres).toHaveFocus();
		await genres.fill('adv');
		await button('Exclude Adventure').click();
		await button('Remove excluded Adventure').click();
		await expect.element(genres).toHaveFocus();
		await genres.fill('mys');
		await userEvent.keyboard('{Escape}');
		await expect.element(genres).toHaveValue('');
		await genres.fill('mys');
		await expect.element(button('Include Mystery')).toBeVisible();
		await button('Reset').click();
		await expect.element(genres).toHaveValue('');
		await expect.element(button('Include Mystery')).not.toBeInTheDocument();
	});
});
