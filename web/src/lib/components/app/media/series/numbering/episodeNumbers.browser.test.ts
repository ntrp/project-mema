import { mount, unmount, type Component } from 'svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import '../../../../../../styles.css';
import RenderWithAppShell from '$lib/components/rendered/RenderWithAppShell.svelte';
import { createAppShell } from '$lib/components/rendered/appShellTestData';
import MediaItemDetailRoute from '$lib/features/library/MediaItemDetailRoute.svelte';
import type { MediaItem } from '$lib/settings/types';
import { ids, series } from './numberFixtures';

const client = vi.hoisted(() => ({ PUT: vi.fn(), DELETE: vi.fn() }));
vi.mock('$lib/api/client', () => ({ client }));
vi.mock(import('$lib/features/activity/api'), async (load) => ({
	...(await load()),
	listDownloadActivity: async () => ({ activities: [] })
}));
vi.mock(import('$lib/features/library/api'), async (load) => ({
	...(await load()),
	listMediaItems: async () => ({ items: [item] })
}));

let item: MediaItem;
let mounted: object;
const endpoint = '/media/items/{id}/seasons/{seasonId}/episodes/{episodeId}/numbering';
const params = { path: { id: 'item-1', ...ids } };
const button = (name: string) => page.getByRole('button', { name, exact: true });
const field = (name: string) => page.getByRole('spinbutton', { name, exact: true });
const panel = page.getByRole('region', { name: 'Numbering for S00E01' });
const note = page.getByRole('textbox', { name: 'Note' });
const add = button('Add override for S00E01');
const clear = button('Clear override for S00E01');
const submit = button('Save override');

async function show(options: Partial<MediaItem> = {}, isAdmin = true) {
	item = series(options);
	const app = createAppShell({ isAdmin });
	mounted = mount(RenderWithAppShell, {
		target: document.body,
		props: {
			app,
			component: MediaItemDetailRoute as unknown as Component<Record<string, unknown>>,
			componentProps: { id: item.id, mediaType: item.type }
		}
	});
	await page.getByText('Specials', { exact: true }).click();
	await expect.element(page.getByRole('heading', { name: /The OVA/ })).toBeVisible();
	return app;
}

function response(updated: Partial<MediaItem>) {
	return async () => {
		item = { ...item, ...updated };
		return { data: item };
	};
}

afterEach(async () => {
	if (mounted) await unmount(mounted);
	document.body.replaceChildren();
	vi.resetAllMocks();
});

it('retains the original library episode for search but previews the effective variants', async () => {
	await show();
	await button('Manual search').click();
	await expect
		.element(page.getByRole('textbox', { name: 'Search query' }))
		.toHaveValue('The Stars s0e1');
	await button('Show search query variants').hover();
	await expect.element(page.getByRole('tooltip')).toHaveTextContent('The Stars 29');
	await userEvent.keyboard('{Escape}');
	await userEvent.keyboard('{Escape}');
	await expect.element(add).toBeVisible();
});

it('keeps standard episodes free of overrides', async () => {
	await show({ contentKind: 'standard' });
	expect(panel.query()).toBeNull();
});

it('keeps season searches and monitor actions on the library coordinates after an override', async () => {
	const local = { ...ids, seasonNumber: 2, episodeNumber: 42 };
	const app = await show({
		episodeNumberOverrides: [local],
		effectiveEpisodeNumbers: [{ ...local, source: 'local' }]
	});
	await expect.element(panel).toHaveTextContent('Effective · S02E42 (Local override)');
	await button('Manual season search').click();
	await expect
		.element(page.getByRole('textbox', { name: 'Search query' }))
		.toHaveValue('The Stars s0');
	await userEvent.keyboard('{Escape}');
	await button('The OVA not monitored. Click to monitor this episode').click();
	expect(app.saveMediaItemOptions).toHaveBeenLastCalledWith(
		item,
		expect.objectContaining({ monitorSeasonName: 'Specials', monitorEpisodeNumber: 1 })
	);
	await button('Specials not monitored. Click to monitor all episodes in this season').click();
	expect(app.saveMediaItemOptions).toHaveBeenLastCalledWith(
		item,
		expect.objectContaining({ monitorSeasonName: 'Specials', seasonMonitored: true })
	);
});

it('shows provider and inactive saved values to viewers without edit controls', async () => {
	await show(
		{
			numberingStrategy: 'anidb_absolute',
			episodeNumberOverrides: [{ ...ids, absoluteNumber: 9, note: 'Alternate' }]
		},
		false
	);
	await expect.element(panel).toHaveTextContent('Effective · Absolute 29 (AniDB)');
	await expect.element(panel).toHaveTextContent('Saved override · Absolute 9');
	await expect.element(panel).toHaveTextContent('Alternate');
	await expect.element(panel).toHaveTextContent('Inactive');
	expect(panel.getByRole('button').query()).toBeNull();
});

it('explains inactive numbering on episodes without provider facts', async () => {
	await show({
		numberingStrategy: 'tvdb_season_episode',
		episodeNumbering: [],
		effectiveEpisodeNumbers: []
	});
	await expect.element(panel).toHaveTextContent('No provider numbers recorded');
	await expect.element(panel).toHaveTextContent('Effective · S00E01 (Library)');
	await add.click();
	await expect.element(page.getByRole('dialog')).toHaveTextContent('Provider review → Episodes');
	await button('Cancel').click();
	expect(client.PUT).not.toHaveBeenCalled();
});

it('validates, saves a special, edits it to absolute, and only clears after confirmation', async () => {
	await show();
	await add.click();
	await button('Number format').click();
	await page.getByRole('option', { name: 'Season and episode' }).click();
	await expect.element(button('Number format')).toHaveTextContent('Season and episode');
	await field('Episode').fill('0');
	await submit.click();
	await expect.element(page.getByRole('alert')).toHaveTextContent('Enter an episode');
	expect(client.PUT).not.toHaveBeenCalled();
	await field('Episode').fill('4');
	await note.fill('  OVA split  ');
	const local = { ...ids, seasonNumber: 0, episodeNumber: 4, note: 'OVA split' };
	client.PUT.mockResolvedValueOnce({ error: { message: 'Try later' } }).mockImplementationOnce(
		response({
			episodeNumberOverrides: [local],
			effectiveEpisodeNumbers: [{ ...local, source: 'local' }]
		})
	);
	await submit.click();
	await expect.element(page.getByRole('alert')).toHaveTextContent('Try later');
	await submit.click();
	await expect.element(panel).toHaveTextContent('Effective · S00E04 (Local override)');
	await expect.element(panel).toHaveTextContent('AniDB · Absolute 29');
	expect(client.PUT).toHaveBeenLastCalledWith(endpoint, {
		params,
		body: { seasonNumber: 0, episodeNumber: 4, note: 'OVA split' }
	});
	await button('Edit override for S00E01').click();
	await expect.element(note).toHaveValue('OVA split');
	await button('Number format').click();
	await page.getByRole('option', { name: 'Absolute number' }).click();
	await expect.element(button('Number format')).toHaveTextContent('Absolute number');
	await field('Absolute episode').fill('1001');
	await note.clear();
	const absolute = { ...ids, absoluteNumber: 1001 };
	client.PUT.mockImplementationOnce(
		response({
			episodeNumberOverrides: [absolute],
			effectiveEpisodeNumbers: [{ ...absolute, source: 'local' }]
		})
	);
	await submit.click();
	await expect.element(panel).toHaveTextContent('Effective · Absolute 1001 (Local override)');
	expect(client.PUT).toHaveBeenLastCalledWith(endpoint, { params, body: { absoluteNumber: 1001 } });
	await clear.click();
	await expect
		.element(page.getByRole('dialog', { name: 'Clear numbering override?' }))
		.toBeVisible();
	await userEvent.keyboard('{Escape}');
	await expect.element(clear).toHaveFocus();
	expect(client.DELETE).not.toHaveBeenCalled();
	client.DELETE.mockImplementationOnce(response(series({ episodeNumberOverrides: [] })));
	await clear.click();
	await button('Clear override').click();
	await expect.element(add).toBeVisible();
	expect(client.DELETE).toHaveBeenCalledWith(endpoint, { params });
	await expect.element(panel).toHaveTextContent('Effective · Absolute 29 (AniDB)');
});
