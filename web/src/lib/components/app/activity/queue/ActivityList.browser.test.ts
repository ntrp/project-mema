import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import ActivityList from '../ActivityList.svelte';
import type { DownloadActivity, ReleaseBlocklistItem } from '$lib/settings/types';

const time = '2026-10-28T15:00:00Z';
const common = {
	id: 'item',
	mediaItemId: 'film',
	mediaType: 'movie' as const,
	mediaTitle: 'The Crossing',
	releaseTitle: 'The.Crossing',
	indexerName: 'Catalog',
	indexerProtocol: 'torrent' as const,
	downloadClientName: 'Client',
	createdAt: time,
	updatedAt: time
};
const blocked: ReleaseBlocklistItem = {
	...common,
	reason: 'Unavailable',
	source: 'client',
	temporary: false
};
const failed: DownloadActivity = {
	...common,
	status: 'failed',
	failureType: 'import',
	error: 'Needs review',
	downloadUrl: '',
	progressPercent: 100,
	clientFiles: [{ path: '/downloads/test.mkv', complete: true, sizeBytes: 32 }]
};
const button = (name: string) => page.getByRole('button', { name, exact: true });
const props = () => ({
	activities: [failed],
	loading: false,
	canManage: true,
	onRefresh: vi.fn(),
	onCancel: vi.fn(),
	onRetry: vi.fn(),
	onDelete: vi.fn()
});

describe('Activity', () => {
	it('exposes a named download progress indicator', async () => {
		mountAction(ActivityList, {
			...props(),
			activities: [{ ...failed, status: 'downloading', progressPercent: 35 }]
		});
		await expect
			.element(page.getByRole('progressbar', { name: 'Download progress' }))
			.toHaveAttribute('aria-valuenow', '35');
	});
	it('requires confirmation for each scope of blocklist removal', async () => {
		const remove = vi.fn();
		const clear = vi.fn();
		mountAction(ActivityList, {
			...props(),
			section: 'blocklist',
			releaseBlocklist: [blocked],
			onDeleteReleaseBlocklistItem: remove,
			onClearReleaseBlocklist: clear
		});
		await button('Remove The.Crossing from blocklist').click();
		expect(remove).not.toHaveBeenCalled();
		await button('Cancel').click();
		await button('Remove The.Crossing from blocklist').click();
		await button('Remove').click();
		expect(remove).toHaveBeenCalledWith(blocked);
		await button('Clear all').click();
		const dialog = page.getByRole('dialog', { name: 'Clear blocklist' });
		expect(clear).not.toHaveBeenCalled();
		await dialog.getByRole('button', { name: 'Clear all' }).click();
		expect(clear).toHaveBeenCalledOnce();
	});
	it('provides keyboard access to full titles and failure details', async () => {
		await page.viewport(1360, 900);
		mountAction(ActivityList, { ...props(), canManage: false });
		page.getByRole('checkbox', { name: 'Select The.Crossing' }).element().focus();
		await userEvent.keyboard('{Tab}');
		await expect.element(button('The.Crossing')).toHaveFocus();
		await expect.element(page.getByRole('tooltip')).toHaveTextContent('The.Crossing');
		await userEvent.keyboard('{Escape}');
		await expect.element(page.getByRole('tooltip')).not.toBeInTheDocument();
		button('Client').element().focus();
		await userEvent.keyboard('{Tab}');
		await expect.element(button('failed status: Needs review: 1 client file(s)')).toHaveFocus();
		await expect.element(page.getByRole('tooltip')).toHaveTextContent('/downloads/test.mkv');
		await expect.element(button('Manual import The.Crossing')).not.toBeInTheDocument();
	});
	it('preserves the import draft after an error and refreshes on success', async () => {
		const onManualImport = vi
			.fn()
			.mockRejectedValueOnce(new Error('File moved'))
			.mockResolvedValueOnce(undefined);
		const actions = props();
		mountAction(ActivityList, { ...actions, onManualImport });
		await button('Manual import The.Crossing').click();
		const path = page.getByRole('textbox', { name: 'Source path' });
		await path.fill('/downloads/film.mkv');
		await button('Import mode, Hardlink').click();
		await page.getByRole('option', { name: 'Copy' }).click();
		await button('Import').click();
		await expect.element(page.getByRole('alert')).toHaveTextContent('File moved');
		expect(onManualImport).toHaveBeenCalledWith(
			'item',
			expect.objectContaining({ importMode: 'copy', sourcePath: '/downloads/film.mkv' })
		);
		await expect.element(path).toHaveValue('/downloads/film.mkv');
		await expect.element(button('Import mode, Copy')).toBeVisible();
		await button('Import').click();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		expect(actions.onRefresh).toHaveBeenCalledOnce();
	});
});
