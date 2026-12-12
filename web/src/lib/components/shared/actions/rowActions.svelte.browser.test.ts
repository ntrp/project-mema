import { on } from 'svelte/events';
import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import MediaSeasonActions from '$lib/components/app/media/series/MediaSeasonActions.svelte';
import LanguageTable from '$lib/components/settings/languages/LanguageTable.svelte';
import LibraryFolderAccordion from '$lib/components/settings/library/LibraryFolderAccordion.svelte';
import LibraryFolderTable from '$lib/components/settings/library/LibraryFolderTable.svelte';
import PathMappingSettings from '$lib/components/settings/library/PathMappingSettings.svelte';
import SystemJobLogsDialog from '$lib/components/settings/system/jobs/SystemJobLogsDialog.svelte';
import TagSettings from '$lib/components/settings/tags/TagSettings.svelte';
import { language, systemJobExecution, tag } from '$lib/components/rendered/appShellTestValues';
import type { LibraryFolder } from '$lib/settings/types';
import { mountAction } from './actionTestHarness';

const date = '2026-07-03T00:00:00Z';
const timestamps = { createdAt: date, updatedAt: date };
const folders: LibraryFolder[] = [
	{ id: 'm', kind: 'movie', path: '/movies', manual: false, ...timestamps },
	{ id: 's', kind: 'series', path: '/series', manual: true, ...timestamps }
];
const button = (name: string) => page.getByRole('button', { name, exact: true });

async function activate(name: string) {
	button(name).element().focus();
	await userEvent.keyboard('{Enter}');
}

describe('Row actions', () => {
	it('keeps keyboard activation inside the season row and respects permissions', async () => {
		const onManualSearch = vi.fn();
		const parentAction = vi.fn();
		const target = mountAction(MediaSeasonActions, {
			canManage: false,
			busy: false,
			onAutoSearch: vi.fn(),
			onManualSearch
		});
		on(target, 'keydown', parentAction);
		on(target, 'click', parentAction);
		await expect.element(button('Automatic season search')).toBeDisabled();
		await userEvent.keyboard('{Tab}{Enter}');
		expect(onManualSearch).toHaveBeenCalledOnce();
		expect(parentAction).not.toHaveBeenCalled();
	});

	it('targets the named language while another row is being deleted', async () => {
		const german = language();
		const onEdit = vi.fn();
		const onDelete = vi.fn();
		mountAction(LanguageTable, {
			languages: [language({ code: 'eng', displayName: 'English' }), german],
			deletingCode: 'eng',
			onEdit,
			onDelete
		});
		await expect.element(button('Deleting English')).toBeDisabled();
		await activate('Edit German');
		await activate('Delete German');
		expect(onEdit).toHaveBeenCalledWith(german);
		expect(onDelete).toHaveBeenCalledWith(german);
	});

	it('scans only idle folders and confirms deletion of the selected path', async () => {
		const onScan = vi.fn();
		const onDelete = vi.fn();
		mountAction(LibraryFolderTable, { folders, scanningLibraryFolderId: 'm', onScan, onDelete });
		await expect.element(button('Scan /movies')).toBeDisabled();
		await activate('Scan /series');
		expect(onScan).toHaveBeenCalledWith('s');
		await activate('Delete /series');
		await expect.element(button('Cancel')).toHaveFocus();
		await expect.element(page.getByRole('dialog')).toHaveTextContent('/series');
		expect(onDelete).not.toHaveBeenCalled();
		await button('Delete folder').click();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		expect(onDelete).toHaveBeenCalledWith('s');
	});

	it('separates scan, stop and manual controls from folder expansion', async () => {
		const onScan = vi.fn();
		const onStopScan = vi.fn();
		const onManualChange = vi.fn();
		mountAction(LibraryFolderAccordion, {
			folders,
			scansByFolder: {},
			scanningFolderId: 's',
			openFolderId: 's',
			qualityProfiles: [],
			metadataProviders: [],
			onScan,
			onStopScan,
			onManualChange,
			onDelete: vi.fn(),
			onSearchMatch: vi.fn(),
			onImport: vi.fn(),
			onResetImport: vi.fn()
		});
		await activate('Stop scanning /series');
		expect(onStopScan).toHaveBeenCalledWith('s');
		await page.getByRole('switch', { name: 'Manual only' }).first().click();
		expect(onManualChange).toHaveBeenCalledWith('m', true);
		expect(onScan).not.toHaveBeenCalled();
		await activate('Scan /movies');
		expect(onScan).toHaveBeenCalledWith('m');
		const hint = page.getByText('Open or scan this folder to review media.');
		await expect.element(hint).toBeVisible();
		await page.getByRole('button', { name: /^\/movies/ }).click();
		await expect.element(hint).not.toBeInTheDocument();
		expect(onScan).toHaveBeenCalledOnce();
	});

	it('identifies both sides of a path mapping and supports cancelling removal', async () => {
		const onDelete = vi.fn();
		const form = $state({ clientPath: '/inbox', appPath: '/storage' });
		const onSave = vi.fn((event: SubmitEvent) => {
			event.preventDefault();
			form.clientPath = form.appPath = '';
		});
		mountAction(PathMappingSettings, {
			mappings: [{ id: 'p', clientPath: '/downloads', appPath: '/mnt/files', ...timestamps }],
			form,
			saving: false,
			onSave,
			onDelete
		});
		await activate('Delete path mapping');
		await expect.element(button('Cancel')).toHaveFocus();
		const dialog = page.getByRole('dialog');
		await expect.element(dialog).toHaveTextContent('/downloads');
		await expect.element(dialog).toHaveTextContent('/mnt/files');
		await button('Cancel').click();
		await expect.element(dialog).not.toBeInTheDocument();
		expect(onDelete).not.toHaveBeenCalled();
		await button('Add path').click();
		await expect.element(page.getByRole('textbox', { name: 'Client path' })).toHaveValue('/inbox');
		await expect.element(page.getByRole('textbox', { name: 'App path' })).toHaveValue('/storage');
		await button('Save mapping').click();
		expect(onSave).toHaveBeenCalledOnce();
		await expect.element(dialog).not.toBeInTheDocument();
	});

	it('opens the tag editor and keeps deleting a separate confirmed action', async () => {
		const current = tag({ name: 'Priority' });
		const onDelete = vi.fn();
		const onEdit = vi.fn();
		const onCancel = vi.fn();
		const form = $state({ id: current.id, name: current.name });
		mountAction(TagSettings, {
			tags: [current],
			form,
			saving: false,
			onSave: vi.fn(),
			onCancel,
			onEdit,
			onDelete
		});
		await activate('Edit Priority');
		expect(onEdit).toHaveBeenCalledWith(current);
		await expect.element(page.getByRole('textbox', { name: 'Name' })).toHaveValue('Priority');
		await button('Cancel').click();
		expect(onCancel).toHaveBeenCalledOnce();
		await activate('Delete Priority');
		await expect.element(button('Cancel')).toHaveFocus();
		expect(onDelete).not.toHaveBeenCalled();
		await button('Delete tag').click();
		await expect.element(page.getByRole('dialog')).not.toBeInTheDocument();
		expect(onDelete).toHaveBeenCalledWith(current.id);
	});

	it('exposes log severity, optional details and a keyboard dismissal', async () => {
		const onClose = vi.fn();
		const meta = { riverJobId: 7, createdAt: date };
		mountAction(SystemJobLogsDialog, {
			execution: systemJobExecution({ riverJobId: 7 }),
			loading: false,
			onClose,
			logs: [
				{ ...meta, id: 1, severity: 'info', message: 'Started', data: {} },
				{ ...meta, id: 2, severity: 'warning', message: 'Retrying', data: {} },
				{ ...meta, id: 3, severity: 'error', message: 'Failed', data: { attempt: 3 } }
			]
		});
		const dialog = page.getByRole('dialog', { name: 'Execution logs' });
		await expect.element(dialog).toHaveTextContent('Job 7');
		for (const severity of ['info', 'warning', 'error']) {
			await expect.element(dialog.getByText(severity, { exact: true })).toBeVisible();
		}
		expect(dialog.element().querySelectorAll('pre')).toHaveLength(1);
		await expect.element(dialog).toHaveTextContent('"attempt": 3');
		await userEvent.keyboard('{Escape}');
		expect(onClose).toHaveBeenCalledOnce();
	});
});
