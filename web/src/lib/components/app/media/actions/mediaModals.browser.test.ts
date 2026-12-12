import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { tag } from '$lib/components/rendered/appShellTestValues';
import type { LibraryFolder, MediaItem, MediaRenamePreviewRow } from '$lib/settings/types';
import MediaActionModal from './MediaActionModal.svelte';
import MediaDeleteModal from './MediaDeleteModal.svelte';
import MediaDetailActions from './MediaDetailActions.svelte';
import MediaRootPanel from '../collection/MediaRootPanel.svelte';
import MediaRenameModal from '../files/MediaRenameModal.svelte';

const renameResource = vi.hoisted(() => vi.fn());
vi.mock('$lib/features/library/resources/fileRename.svelte', () => ({
	createMediaRenameResource: renameResource
}));
vi.mock('$lib/features/settings/resources/filePolicies.svelte', () => ({
	createFileNamingResource: () => ({ query: { data: { movieFolderFormat: '{movie_title}' } } })
}));

function folder(id: string, path: string, kind: LibraryFolder['kind'] = 'movie'): LibraryFolder {
	return { id, path, kind, manual: false, createdAt: '', updatedAt: '' };
}
const libraryFolders = [
	folder('one', '/movies'),
	folder('two', '/archive'),
	folder('tv', '/series', 'series')
];
const qualityProfiles = [
	{ id: 'hd', name: '1080p' },
	{ id: 'sd', name: 'SD' }
];
const item: MediaItem = {
	id: 'movie',
	title: 'Arrival',
	type: 'movie',
	monitored: true,
	status: 'downloaded',
	monitorMode: 'only_media',
	minimumAvailability: 'released',
	libraryFolderId: libraryFolders[0].id,
	qualityProfileId: 'hd',
	mediaFolderPath: '/movies/Arrival',
	filePaths: ['/movies/Arrival/a.mkv'],
	metadataFilePaths: ['/movies/Arrival/a.nfo'],
	createdAt: '',
	updatedAt: ''
};
const button = (name: string) => page.getByRole('button', { name, exact: true });
const checkbox = (name: string) => page.getByRole('checkbox', { name, exact: true });
async function choose(field: string, value: string) {
	await button(field).click();
	await page.getByRole('option', { name: value, exact: true }).click();
}

function mountAdd(isAdmin: boolean, folders = libraryFolders) {
	const onConfirm = vi.fn();
	mountAction(MediaActionModal, {
		candidate: { title: 'The Crossing', type: 'serie' },
		isAdmin,
		libraryFolders: folders,
		qualityProfiles,
		tags: [tag({ name: 'Watchlist' })],
		saving: false,
		onClose: vi.fn(),
		onConfirm
	});
	return onConfirm;
}

describe('media action dialogs', () => {
	it('submits the selected series options, matching folder, tags and search preference', async () => {
		const onConfirm = mountAdd(true);
		await expect.element(button('Library folder')).toHaveTextContent('/series');
		await choose('Series type', 'Daily / Date');
		await choose('Monitor', 'Future episodes');
		await choose('Quality profile', 'SD');
		await choose('Minimum availability', 'Announced');
		await button('Watchlist').click();
		await checkbox('Start searching').click();
		await button('Add').click();
		expect(onConfirm).toHaveBeenCalledWith({
			libraryFolderId: 'tv',
			qualityProfileId: 'sd',
			tags: ['Watchlist'],
			seriesType: 'daily',
			monitorMode: 'future_episodes',
			minimumAvailability: 'announced',
			startSearch: false
		});
	});

	it('explains why an administrator cannot submit without a library', async () => {
		mountAdd(true, []);
		await expect.element(page.getByRole('alert')).toHaveTextContent('Add a library folder');
		await expect.element(button('Add')).toBeDisabled();
	});

	it('allows a request without exposing administrative choices', async () => {
		const onConfirm = mountAdd(false, []);
		await expect.element(button('Request')).toBeEnabled();
		await expect.element(button('Library folder')).not.toBeInTheDocument();
		await button('Request').click();
		expect(onConfirm).toHaveBeenCalledOnce();
	});

	it('preserves availability when changing the profile from media details', async () => {
		const onSaveOptions = vi.fn();
		mountAction(MediaDetailActions, {
			item,
			qualityProfiles,
			onSaveOptions,
			onRefreshMetadata: vi.fn(),
			onDelete: vi.fn()
		});
		await choose('Quality Profile', 'SD');
		expect(onSaveOptions).toHaveBeenCalledWith(item, {
			qualityProfileId: 'sd',
			minimumAvailability: 'released'
		});
	});

	it('previews the new root and saves only when a different matching folder is chosen', async () => {
		const onSaveOptions = vi.fn();
		mountAction(MediaRootPanel, { item, libraryFolders, canManage: true, onSaveOptions });
		await button('Edit media root').click();
		const dialog = page.getByRole('dialog', { name: 'Edit media root' });
		await expect.element(button('Save')).toBeDisabled();
		await choose('Library root', '/archive');
		await expect.element(dialog).toHaveTextContent('/archive/Arrival');
		await button('Save').click();
		expect(onSaveOptions).toHaveBeenCalledWith(item, { libraryFolderId: 'two' });
		await expect.element(dialog).not.toBeInTheDocument();
	});

	it('counts media and metadata and honours the keep-files choice at confirmation', async () => {
		const onDelete = vi.fn();
		mountAction(MediaDeleteModal, { item, deleting: false, onClose: vi.fn(), onDelete });
		await expect.element(page.getByRole('dialog')).toHaveTextContent('2 files');
		await checkbox('Keep media files').click();
		expect(onDelete).not.toHaveBeenCalled();
		await button('Delete').click();
		expect(onDelete).toHaveBeenCalledWith(true);
	});
});

function mountRename() {
	const rows: MediaRenamePreviewRow[] = [
		{
			currentPath: item.filePaths[0],
			proposedPath: '/movies/Arrival/Arrival.mkv',
			status: 'safe',
			messages: []
		},
		{
			currentPath: item.metadataFilePaths[0],
			proposedPath: '',
			status: 'missing',
			messages: ['File missing']
		}
	];
	const data = { rows };
	const mutateAsync = vi.fn().mockResolvedValue({ appliedCount: 1 });
	const onApplied = vi.fn();
	const onClose = vi.fn();
	renameResource.mockReturnValue({
		preview: { data, isFetching: false, refetch: async () => ({ data }) },
		naming: { isFetching: false, refetch: vi.fn() },
		apply: { isPending: false, mutateAsync }
	});
	mountAction(MediaRenameModal, { item, onApplied, onClose });
	return { mutateAsync, onApplied, onClose };
}

describe('file rename review', () => {
	it('excludes missing files from bulk selection and applies only selected safe paths', async () => {
		const { mutateAsync, onApplied } = mountRename();
		await expect.element(checkbox('Rename a.mkv')).toBeChecked();
		await expect.element(checkbox('Rename a.nfo')).toBeDisabled();
		await checkbox('Select all safe rename rows').click();
		await expect.element(button('Apply 0')).toBeDisabled();
		await checkbox('Rename a.mkv').click();
		await button('Apply 1').click();
		expect(mutateAsync).toHaveBeenCalledWith(item.filePaths);
		await expect.element(button('Apply 0')).toBeDisabled();
		expect(onApplied).toHaveBeenCalledOnce();
	});

	it('announces an apply error, preserves the selection and allows keyboard dismissal', async () => {
		const { mutateAsync, onApplied, onClose } = mountRename();
		mutateAsync.mockRejectedValueOnce(new Error('File is locked'));
		await button('Apply 1').click();
		await expect.element(page.getByRole('alert')).toHaveTextContent('File is locked');
		await expect.element(checkbox('Rename a.mkv')).toBeChecked();
		expect(onApplied).not.toHaveBeenCalled();
		await userEvent.keyboard('{Escape}');
		await expect.poll(() => onClose.mock.calls.length).toBe(1);
	});
});
