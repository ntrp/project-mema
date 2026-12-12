import { mount, unmount, type Component } from 'svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import RenderWithAppShell from '$lib/components/rendered/RenderWithAppShell.svelte';
import { createAppShell } from '$lib/components/rendered/appShellTestData';
import MediaItemDetailRoute from '$lib/features/library/MediaItemDetailRoute.svelte';
import type { MediaItem } from '$lib/settings/types';
import ReleaseSearchQueryInput from '../../release-search/ReleaseSearchQueryInput.svelte';
import { releaseSearchQueryVariants } from '../../release-search/releaseSearchQuery';
import { anime, local, provider } from './aliasFixtures';
import type { Alias } from './aliases';

const client = vi.hoisted(() => ({ POST: vi.fn(), PUT: vi.fn(), DELETE: vi.fn() }));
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
let component: object;
const button = (name: string) => page.getByRole('button', { name, exact: true });
const panel = page.getByRole('region', { name: 'Anime aliases' });
const aliasInput = page.getByRole('textbox', { name: 'Alias', exact: true });
const languageInput = page.getByRole('textbox', { name: 'Language' });

async function show(overrides: Partial<MediaItem> = {}, isAdmin = true) {
	item = anime(overrides);
	render(MediaItemDetailRoute, { id: item.id, mediaType: item.type }, isAdmin);
	await expect.element(page.getByRole('heading', { name: item.title })).toBeVisible();
}

function render<T extends Record<string, unknown>>(
	view: Component<T>,
	componentProps: T,
	isAdmin = true
) {
	component = mount(RenderWithAppShell, {
		target: document.body,
		props: {
			app: createAppShell({ isAdmin }),
			component: view as unknown as Component<Record<string, unknown>>,
			componentProps
		}
	});
}

function respond(...aliases: Alias[]) {
	return async () => {
		item = { ...item, aliases };
		return { data: { aliases } };
	};
}

afterEach(async () => {
	if (component) await unmount(component);
	document.body.replaceChildren();
	vi.resetAllMocks();
});

it('shows anime series aliases to viewers with provenance and no actions', async () => {
	await show({ type: 'serie' }, false);
	await expect.element(page.getByRole('list', { name: 'Local aliases' })).toHaveTextContent('Star');
	const metadata = page.getByRole('list', { name: 'Provider aliases' });
	await expect.element(metadata).toHaveTextContent('Romaji · ja-Latn · AniList · title.romaji');
	expect(panel.getByRole('button').all()).toHaveLength(0);
});

it('hides the alias panel on standard media', async () => {
	await show({ contentKind: 'standard' });
	expect(panel.query()).toBeNull();
});

it('previews only enabled aliases in the release search tooltip', async () => {
	const title = anime({ aliases: [provider, { ...local, alias: 'Stella', enabled: false }] });
	render(ReleaseSearchQueryInput, {
		overrideQuery: false,
		customQuery: title.title,
		queryVariants: releaseSearchQueryVariants(title)
	});
	await button('Show search query variants').hover();
	const tooltip = page.getByRole('tooltip');
	await expect.element(tooltip).toHaveTextContent(provider.alias);
	await expect.element(tooltip).not.toHaveTextContent('Stella');
	await page.getByRole('checkbox', { name: 'Override' }).click();
	await expect
		.element(page.getByRole('textbox', { name: 'Search query' }))
		.not.toHaveAttribute('readonly');
});

it('supports toggling provider aliases without offering edit or delete', async () => {
	await show();
	const group = page.getByRole('list', { name: 'Provider aliases' });
	expect(group.getByRole('button').all()).toHaveLength(1);
	client.PUT.mockImplementationOnce(respond({ ...provider, enabled: false }, local));
	await button('Disable Hoshi').click();
	await expect.element(group).toHaveTextContent('Disabled');
	expect(client.PUT).toHaveBeenCalledWith(
		'/media/items/{id}/aliases/{aliasId}/enabled',
		expect.objectContaining({
			params: { path: { id: item.id, aliasId: provider.id } },
			body: { enabled: false }
		})
	);
	client.PUT.mockImplementationOnce(respond(provider, local));
	await button('Enable Hoshi').click();
	await expect.element(group).toHaveTextContent('Enabled');
});

it('validates, preserves input on failure and adds an alias with the keyboard', async () => {
	await show({ aliases: [] });
	await expect.element(panel).toHaveTextContent('No local aliases yet.');
	await button('Add alias').click();
	await aliasInput.fill('---');
	await userEvent.keyboard('{Enter}');
	const error = page.getByRole('alert');
	await expect.element(error).toHaveTextContent('at least one letter or number');
	expect(client.POST).not.toHaveBeenCalled();
	client.POST.mockResolvedValueOnce({ error: { message: 'Duplicate local alias' } });
	await aliasInput.fill('Star!');
	await button('Save alias').click();
	await expect.element(error).toHaveTextContent('Duplicate local alias');
	await expect.element(aliasInput).toHaveValue('Star!');
	client.POST.mockImplementationOnce(respond(local));
	await aliasInput.fill('  Star  ');
	await languageInput.fill(' en ');
	await userEvent.keyboard('{Enter}');
	await expect.element(button('Edit Star')).toBeVisible();
	expect(client.POST).toHaveBeenLastCalledWith(
		'/media/items/{id}/aliases',
		expect.objectContaining({
			params: { path: { id: item.id } },
			body: { alias: 'Star', kind: 'synonym', language: 'en' }
		})
	);
});

it('edits a disabled local alias without enabling it and confirms deletion', async () => {
	await show();
	const disabled = { ...local, enabled: false };
	client.PUT.mockImplementationOnce(respond(provider, disabled));
	await button('Disable Star').click();
	await expect.element(button('Enable Star')).toBeVisible();
	await button('Edit Star').click();
	await expect.element(aliasInput).toHaveValue('Star');
	await aliasInput.fill('星');
	await languageInput.fill('');
	await button('Kind').click();
	await page.getByRole('option', { name: 'Native' }).click();
	await expect.element(button('Kind')).toHaveTextContent('Native');
	client.PUT.mockImplementationOnce(
		respond(provider, { ...disabled, alias: '星', kind: 'native', language: undefined })
	);
	await button('Save alias').click();
	await expect.element(button('Enable 星')).toBeVisible();
	expect(client.PUT).toHaveBeenLastCalledWith(
		'/media/items/{id}/aliases/{aliasId}',
		expect.objectContaining({
			params: { path: { id: item.id, aliasId: local.id } },
			body: { alias: '星', kind: 'native' }
		})
	);
	await button('Delete 星').click();
	await button('Cancel').click();
	expect(client.DELETE).not.toHaveBeenCalled();
	client.DELETE.mockImplementationOnce(respond(provider));
	await button('Delete 星').click();
	await button('Delete alias').click();
	await expect.element(panel).toHaveTextContent('No local aliases yet.');
	expect(client.DELETE).toHaveBeenCalledWith(
		'/media/items/{id}/aliases/{aliasId}',
		expect.objectContaining({
			params: { path: { id: item.id, aliasId: local.id } }
		})
	);
});
