import { mount, unmount, type Component } from 'svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import '../../../../../../styles.css';
import RenderWithAppShell from '$lib/components/rendered/RenderWithAppShell.svelte';
import { createAppShell } from '$lib/components/rendered/appShellTestData';
import { anime } from '../aliases/aliasFixtures';
import ProviderReview from './ProviderReview.svelte';
import { alternative, comparison, primary } from './reviewFixtures';

const client = vi.hoisted(() => ({ GET: vi.fn(), PUT: vi.fn() }));
vi.mock('$lib/api/client', () => ({ client }));

const button = (name: string) => page.getByRole('button', { name, exact: true });
const review = button('Provider review');
const dialog = page.getByRole('dialog', { name: 'Provider review' });
const useTitle = button('Use AniList #22 for Title');
const confirm = button('Use source');
let mounted: object;

async function show(canManage = true, movie = false) {
	mounted = mount(RenderWithAppShell, {
		target: document.body,
		props: {
			app: createAppShell({ isAdmin: canManage }),
			component: ProviderReview as Component<Record<string, unknown>>,
			componentProps: { item: anime({ type: movie ? 'movie' : 'serie' }), canManage }
		}
	});
	expect(client.GET).not.toHaveBeenCalled();
	await review.click();
	await expect.element(dialog).toBeVisible();
}

afterEach(async () => {
	await unmount(mounted);
	document.body.replaceChildren();
	vi.resetAllMocks();
});

it('shows provider IDs, disagreement and disabled aliases to a read-only viewer', async () => {
	client.GET.mockResolvedValueOnce({ data: comparison() });
	await show(false);
	const title = dialog.getByRole('region', { name: 'Title' });
	await expect.element(title).toHaveTextContent('Conflict');
	await expect.element(title).toHaveTextContent('TMDb #51');
	await expect.element(title).toHaveTextContent('AniList #22');
	await expect.element(title).toHaveTextContent('Current value · The Stars');
	expect(useTitle.query()).toBeNull();
	await button('Aliases').click();
	await expect.element(dialog).toHaveTextContent('No conflicting values');
	await expect.element(dialog).toHaveTextContent('Disabled');
	await expect.element(dialog).toHaveTextContent('Star');
	await button('Episodes 1 conflict').click();
	await expect.element(dialog).toHaveTextContent('S01E02 · Arrival');
	await expect.element(dialog).toHaveTextContent('S01E03');
	expect(button('Apply strategy').query()).toBeNull();
	await userEvent.keyboard('{Escape}');
	await expect.element(review).toHaveFocus();
	expect(client.PUT).not.toHaveBeenCalled();
});

it('shows no conflict for equivalent values and single-source fields on a movie', async () => {
	client.GET.mockResolvedValueOnce({
		data: comparison({
			fields: [
				{
					field: 'title',
					label: 'Title',
					conflict: false,
					values: [primary, { ...alternative, value: ' THE STARS ' }]
				},
				{
					field: 'year',
					label: 'Year',
					conflict: false,
					values: [{ ...primary, value: '2021' }]
				}
			]
		})
	});
	await show(true, true);
	await expect.element(dialog).toHaveTextContent('No conflicting values');
	await expect.element(dialog).toHaveTextContent('2021');
	expect(dialog.getByText('Conflict', { exact: true }).query()).toBeNull();
	expect(dialog.getByRole('button', { name: /Episodes/ }).query()).toBeNull();
});

it('requires confirmation, sends only a source reference and retains both original titles', async () => {
	client.GET.mockResolvedValueOnce({ data: comparison() });
	const saved = comparison();
	saved.fields[1] = {
		...saved.fields[1],
		selectedMappingId: alternative.mappingId,
		effectiveValue: alternative.value,
		values: [
			{ ...primary, selected: false },
			{ ...alternative, selected: true }
		]
	};
	client.PUT.mockResolvedValueOnce({ data: saved });
	await show();
	await useTitle.click();
	await button('Cancel').click();
	expect(client.PUT).not.toHaveBeenCalled();
	await useTitle.click();
	await confirm.click();
	await expect.element(dialog).toHaveTextContent('Library choice saved.');
	expect(client.PUT).toHaveBeenCalledExactlyOnceWith('/media/items/{id}/provider-review', {
		params: { path: { id: 'item-1' } },
		body: { field: 'title', mappingId: 'mapping-2' }
	});
	const title = dialog.getByRole('region', { name: 'Title' });
	await expect.element(title).toHaveTextContent('Current value · Hoshi');
	await expect.element(title).toHaveTextContent('The Stars');
	await expect.element(title).toHaveTextContent('Library choice');
	expect(useTitle.query()).toBeNull();
});

it('retries failed loads and leaves the previous mapping intact on failed replacement', async () => {
	client.GET.mockResolvedValueOnce({ error: { message: 'Load failed' } }).mockResolvedValueOnce({
		data: comparison()
	});
	client.PUT.mockResolvedValueOnce({ error: { message: 'Mapping changed' } });
	await show();
	await expect.element(page.getByRole('alert')).toHaveTextContent('Load failed');
	await button('Retry').click();
	await button('Use AniList #22 for Primary mapping').click();
	await confirm.click();
	await expect.element(page.getByRole('alert')).toHaveTextContent('Mapping changed');
	await expect.element(dialog).toHaveTextContent('Current value · TMDb #51');
	expect(client.PUT.mock.calls[0][1].body).toEqual({ field: 'canonical', mappingId: 'mapping-2' });
});

it('applies a supported numbering strategy without changing episode facts', async () => {
	client.GET.mockResolvedValueOnce({ data: comparison() });
	client.PUT.mockResolvedValueOnce({
		data: comparison({ numberingStrategy: 'tvdb_season_episode' })
	});
	await show();
	await button('Episodes 1 conflict').click();
	await expect.element(button('Apply strategy')).toBeDisabled();
	await button('Numbering strategy').click();
	await page.getByRole('option', { name: 'TVDB seasons and episodes' }).click();
	await expect.element(button('Numbering strategy')).toHaveTextContent('TVDB seasons and episodes');
	await button('Apply strategy').click();
	await button('Use strategy').click();
	await expect.element(dialog).toHaveTextContent('Current strategy · TVDB seasons and episodes');
	expect(client.PUT.mock.calls[0][1].body).toEqual({
		field: 'numberingStrategy',
		numberingStrategy: 'tvdb_season_episode'
	});
	await expect.element(dialog).toHaveTextContent('S01E03');
});

it('keeps long values and every source reachable on a narrow screen', async () => {
	const { innerWidth, innerHeight } = window;
	await page.viewport(320, 568);
	try {
		client.GET.mockResolvedValueOnce({
			data: comparison({
				fields: Array.from({ length: 5 }, (_, i) => ({
					field: 'title',
					label: `Title ${i}`,
					conflict: true,
					values: [primary, { ...alternative, value: 'あ'.repeat(70) }]
				}))
			})
		});
		await show();
		const last = button('Use AniList #22 for Title 4');
		await expect.element(last).toBeVisible();
		const panel = dialog.element();
		expect(panel.scrollWidth).toBeLessThanOrEqual(panel.clientWidth);
		for (const section of panel.querySelectorAll('section')) {
			expect(section.scrollHeight).toBeLessThanOrEqual(section.clientHeight + 1);
		}
		await last.click();
		await expect.element(confirm).toBeVisible();
		await button('Cancel').click();
		await button('Episodes 1 conflict').click();
		const numbering = dialog.getByRole('region', { name: 'Episode numbering' }).element();
		const trigger = button('Numbering strategy').element();
		expect(trigger.getBoundingClientRect().right).toBeLessThan(
			numbering.getBoundingClientRect().right
		);
		expect(trigger.scrollWidth).toBeLessThanOrEqual(trigger.clientWidth);
		expect(numbering.scrollWidth).toBeLessThanOrEqual(numbering.clientWidth);
	} finally {
		await page.viewport(innerWidth, innerHeight);
	}
});
