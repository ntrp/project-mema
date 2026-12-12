import { mount, tick, unmount, type Component } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';

const mocks = vi.hoisted(() => ({
	listIndexerCatalog: vi.fn(),
	listIndexerAppProfiles: vi.fn(),
	listIndexerProxies: vi.fn()
}));

vi.mock('$lib/settings/api', () => mocks);

import RenderWithTooltip from '$lib/components/rendered/RenderWithTooltip.svelte';
import { page, userEvent } from 'vitest/browser';
import IndexerCatalogPicker from '../IndexerCatalogPicker.svelte';
import IndexersSettingsSection from '../IndexersSettingsSection.svelte';
import { emptyIndexerForm } from '$lib/settings/forms';

let component: ReturnType<typeof mount> | undefined;
const target = document.createElement('div');

afterEach(async () => {
	if (component) await unmount(component);
	target.remove();
	component = undefined;
	vi.clearAllMocks();
});

describe('IndexersSettingsSection catalog', () => {
	it('shows loaded indexers and filter choices in the add modal', async () => {
		mocks.listIndexerCatalog.mockResolvedValue({
			entries: [catalogEntry()],
			protocols: ['torrent'],
			languages: ['English'],
			privacy: ['public'],
			categories: [{ id: 2000, name: 'Movies', children: [] }]
		});
		mocks.listIndexerAppProfiles.mockResolvedValue([]);
		mocks.listIndexerProxies.mockResolvedValue([]);
		document.body.append(target);
		const props = sectionProps();
		props.onTestConfig.mockResolvedValue({ success: true, message: 'Connected', latencyMs: 42 });
		component = mount(RenderWithTooltip, {
			target,
			props: {
				component: IndexersSettingsSection as unknown as Component<Record<string, unknown>>,
				componentProps: props
			}
		});
		await tick();

		button('Add indexer').click();

		await vi.waitFor(() => {
			expect(document.body.textContent).toContain('Test Indexer');
		});
		button('All protocols', document.body).click();
		await tick();
		expect(page.getByRole('menuitemcheckbox', { name: 'torrent' }).element()).toBeTruthy();
		await userEvent.keyboard('{Escape}');
		await page.getByText('Test Indexer', { exact: true }).click();
		await page.getByRole('textbox', { name: 'Base URL' }).fill('https://example.test');
		await page.getByRole('button', { name: 'Show secret' }).click();
		await expect.element(page.getByRole('button', { name: 'Hide secret' })).toBeVisible();
		await page.getByRole('button', { name: 'Save indexer' }).click();
		await vi.waitFor(() => expect(props.onSave).toHaveBeenCalledOnce());
		expect(props.onTestConfig).toHaveBeenCalledWith(
			expect.objectContaining({ name: 'Test Indexer' })
		);
		await userEvent.keyboard('{Escape}');
		await vi.waitFor(() => expect(props.onCancel).toHaveBeenCalledOnce());
	});

	it('starts at the first page after changing filters even when the result count is unchanged', async () => {
		const onSelect = vi.fn();
		const catalog = Array.from({ length: 65 }, (_, index) => ({
			...catalogEntry(),
			supportsRss: false,
			supportsSearch: false,
			definitionId: String(index),
			name: `Test Indexer ${index}`
		}));
		document.body.append(target);
		component = mount(RenderWithTooltip, {
			target,
			props: {
				component: IndexerCatalogPicker as unknown as Component<Record<string, unknown>>,
				componentProps: { catalog, onSelect }
			}
		});
		const table = page.getByTestId('indexer-catalog-table').element();
		table.style.cssText = 'height: 150px; overflow: auto';
		table.scrollTop = table.scrollHeight;
		await vi.waitFor(() => expect(target.textContent).toContain('Showing 50 of 65'));
		table.scrollTop = 0;
		await page.getByRole('button', { name: 'Protocol', exact: true }).click();
		await page.getByRole('menuitemcheckbox', { name: 'torrent' }).click();
		await userEvent.keyboard('{Escape}');
		expect(target.textContent).toContain('Showing 25 of 65');
		await page.getByPlaceholder('Search catalog by name').fill('Indexer 1');
		expect(target.textContent).toContain('Test Indexer 10');
		expect(target.textContent).not.toContain('Test Indexer 20');
		page.getByRole('button', { name: 'Test Indexer 10', exact: true }).element().focus();
		await userEvent.keyboard('{Enter}');
		expect(onSelect).toHaveBeenCalledExactlyOnceWith(catalog[10]);
	});
});

function button(label: string, scope: Pick<typeof document.body, 'querySelectorAll'> = target) {
	const element = [...scope.querySelectorAll('button')].find(
		(candidate) => candidate.textContent?.trim() === label
	);
	if (!element) throw new Error(`missing button: ${label}`);
	return element;
}

function sectionProps() {
	let form = $state(emptyIndexerForm());
	return {
		indexers: [],
		indexerSearch: {
			settings: {
				cacheDurationMinutes: 60,
				historyRetentionDays: 14,
				automaticBlocklistExpiryDays: 7
			},
			stats: { totalEntries: 0, activeEntries: 0, expiredEntries: 0, indexerCount: 0 },
			cacheEntries: [],
			historyEntries: [],
			historyTotalEntries: 0,
			historyStats: { totalEntries: 0, cacheHits: 0, cacheMisses: 0, failures: 0 }
		},
		tags: [],
		get form() {
			return form;
		},
		set form(next) {
			form = next;
		},
		saving: false,
		clearingIndexerSearchCache: false,
		savingIndexerSearchSettings: false,
		testResults: {},
		onSave: vi.fn(),
		onCancel: vi.fn(),
		onEdit: vi.fn(),
		onDelete: vi.fn(),
		onTest: vi.fn(),
		onTestConfig: vi.fn(),
		onClearIndexerSearchCache: vi.fn(),
		onSaveIndexerSearchSettings: vi.fn()
	};
}

function catalogEntry() {
	return {
		definitionId: 'test-indexer',
		name: 'Test Indexer',
		implementation: 'Test',
		implementationName: 'Test',
		description: 'Test catalog entry',
		language: 'English',
		protocol: 'torrent',
		privacy: 'public',
		supportsRss: true,
		supportsSearch: true,
		supportsRedirect: false,
		supportsPagination: true,
		capabilities: {
			categories: [{ id: 2000, name: 'Movies', children: [] }],
			searchParams: ['q'],
			movieSearchParams: ['q'],
			tvSearchParams: ['q'],
			musicSearchParams: ['q'],
			bookSearchParams: ['q']
		},
		fields: []
	};
}
