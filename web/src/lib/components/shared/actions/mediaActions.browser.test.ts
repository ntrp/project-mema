import { on } from 'svelte/events';
import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import MediaFileDetailsAccordion from '$lib/components/app/media/files/MediaFileDetailsAccordion.svelte';
import MediaFileSummaryActions from '$lib/components/app/media/files/MediaFileSummaryActions.svelte';
import MediaFileOtherFileActions from '$lib/components/app/media/files/other-files/MediaFileOtherFileActions.svelte';
import { missingRow, type MediaFileRow } from '$lib/components/app/media/files/mediaFiles';
import { mountAction } from './actionTestHarness';

const satisfied = { state: 'satisfied' as const, label: 'OK', details: [] };
const row: MediaFileRow = {
	...missingRow('file', 'Arrival'),
	exists: true,
	path: '/movies/Arrival.mkv',
	chapters: [{ index: 0, title: 'Opening' }],
	requirements: {
		video: satisfied,
		audio: satisfied,
		subtitles: satisfied,
		container: { state: 'pending', label: 'Pending', details: [] }
	}
};

const button = (name: string) => page.getByRole('button', { name, exact: true });

async function press(name: string, key = '{Enter}') {
	button(name).element().focus();
	await userEvent.keyboard(key);
}

describe('Media file keyboard actions', () => {
	it('separates chapter expansion from confirmed deletion', async () => {
		const onDeleteTrack = vi.fn();
		mountAction(MediaFileDetailsAccordion, { row, canManage: true, onDeleteTrack });

		await press('Expand chapters', '{Space}');
		await expect.element(page.getByText('Opening', { exact: false })).toBeVisible();
		await press('Collapse chapters');
		await expect.element(button('Expand chapters')).toHaveAttribute('aria-expanded', 'false');

		await press('Delete embedded track');
		const dialog = page.getByRole('dialog', { name: 'Delete embedded track' });
		await expect.element(dialog).toHaveTextContent('Delete all chapters from this file?');
		await expect.element(button('Cancel')).toHaveFocus();
		await userEvent.keyboard('{Escape}');
		await expect.element(dialog).not.toBeInTheDocument();
		expect(onDeleteTrack).not.toHaveBeenCalled();
		await expect.element(button('Expand chapters')).toHaveAttribute('aria-expanded', 'false');

		await press('Delete embedded track');
		await expect.element(button('Cancel')).toHaveFocus();
		await press('Delete');
		expect(onDeleteTrack).toHaveBeenCalledWith(row, { path: row.path, targetType: 'chapters' });
		await expect.element(dialog).not.toBeInTheDocument();
	});

	it('targets the right file without toggling its parent row', async () => {
		const onPreview = vi.fn();
		const onDelete = vi.fn();
		const onFulfillmentAction = vi.fn();
		const parentAction = vi.fn();
		const target = mountAction(MediaFileSummaryActions, {
			row,
			canManage: true,
			busy: true,
			onAutoSearch: vi.fn(),
			onManualSearch: vi.fn(),
			onPreview,
			onDelete,
			onFulfillmentAction
		});
		on(target, 'click', parentAction);
		on(target, 'keydown', parentAction);
		await expect.element(button('Manual search')).toBeDisabled();
		await press('Preview file');
		expect(onPreview).toHaveBeenCalledOnce();
		await press('Remux container');
		expect(onFulfillmentAction).toHaveBeenCalledWith(row, {
			operation: 'container_remux',
			filePath: row.path,
			targetType: 'video'
		});
		await expect.element(button('Remux container')).toHaveAttribute('aria-busy', 'false');
		await press('Delete file');
		expect(onDelete).toHaveBeenCalledWith(row);
		expect(parentAction).not.toHaveBeenCalled();
	});

	it.each(['missing', 'available'] as const)(
		'offers relevant actions for a %s subtitle',
		async (status) => {
			const subtitle = {
				id: 'sub',
				languageId: 'deu',
				filePath: '/movies/Arrival.de.srt',
				providerName: 'Local',
				format: 'srt',
				selected: true,
				retentionMode: 'external' as const,
				downloadedAt: '2026-07-03T00:00:00Z'
			};
			const onSearch = vi.fn();
			const onManualSearch = vi.fn();
			const onUpdateSubtitle = vi.fn();
			const onDelete = vi.fn();
			mountAction(MediaFileOtherFileActions, {
				file: { type: 'subtitle', path: subtitle.filePath, status },
				languageId: subtitle.languageId,
				subtitle: status === 'available' ? subtitle : undefined,
				subtitleMode: 'mixed',
				canManage: true,
				canSearch: true,
				onSearch,
				onManualSearch,
				onUpdateSubtitle,
				onDelete,
				onFulfillmentAction: vi.fn()
			});
			await press('Manual search subtitle');
			expect(onManualSearch).toHaveBeenCalledWith('deu');
			if (status === 'missing') {
				await expect.element(button('Delete other file')).not.toBeInTheDocument();
				await press('Auto search subtitle');
				expect(onSearch).toHaveBeenCalledWith('deu');
			} else {
				await expect.element(button('Auto search subtitle')).not.toBeInTheDocument();
				await press('Embed subtitle');
				expect(onUpdateSubtitle).toHaveBeenCalledWith(subtitle, {
					selected: true,
					retentionMode: 'mux'
				});
				await press('Delete other file');
				expect(onDelete).toHaveBeenCalledOnce();
			}
		}
	);
});
