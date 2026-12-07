import { mount, unmount } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import LibraryFolderFormTestHost from './LibraryFolderFormTestHost.svelte';
import LibraryFolderTree from './LibraryFolderTree.svelte';

const apiMock = vi.hoisted(() => ({
	listLibraryFolderOptions: vi.fn(),
	createLibraryFolderOption: vi.fn()
}));

vi.mock('$lib/settings/api', () => ({
	listLibraryFolderOptions: apiMock.listLibraryFolderOptions,
	createLibraryFolderOption: apiMock.createLibraryFolderOption
}));

const browserDescribe = typeof document === 'undefined' ? describe.skip : describe;

browserDescribe('LibraryFolderTree', () => {
	let component: object | undefined;

	afterEach(async () => {
		if (component) await unmount(component);
		component = undefined;
		document.body.replaceChildren();
		vi.clearAllMocks();
	});

	it('selects a leaf folder when its row is clicked', () => {
		const onSelect = vi.fn();
		component = mount(LibraryFolderTree, {
			target: document.body,
			props: {
				visibleNodes: [
					{
						name: 'movies',
						path: '/media/movies',
						depth: 0,
						expanded: false,
						loaded: true,
						loading: false,
						error: '',
						children: []
					}
				],
				selectedPath: '/',
				onSelect,
				onToggle: vi.fn()
			}
		});

		const row = folderRow('/media/movies');
		expect(row.textContent?.trim()).toBe('movies');
		expect(row.closest('[role="treeitem"]')?.hasAttribute('aria-expanded')).toBe(false);
		expect(row.closest('[role="treeitem"]')?.querySelectorAll('button')).toHaveLength(1);
		row.click();
		expect(onSelect).toHaveBeenCalledWith('/media/movies');
	});

	it('shows root, preopens the main data path, lazily expands, selects, and creates folders', async () => {
		let created = false;
		apiMock.listLibraryFolderOptions.mockImplementation(async (path?: string) => {
			if (!path) return folderList('/data/media', [{ name: 'movies', path: '/data/media/movies' }]);
			if (path === '/') return folderList('/', [{ name: 'data', path: '/data' }]);
			if (path === '/data') return folderList('/data', [{ name: 'media', path: '/data/media' }]);
			if (path === '/data/media/movies') {
				return folderList(path, created ? [{ name: 'New', path: `${path}/New` }] : []);
			}
			throw new Error(`Unexpected path ${path}`);
		});
		apiMock.createLibraryFolderOption.mockImplementation(async (...args: [string, string]) => {
			const [parentPath, folderName] = args;
			created = true;
			return { name: folderName, path: `${parentPath}/${folderName}` };
		});

		const onSave = vi.fn();
		component = mount(LibraryFolderFormTestHost, {
			target: document.body,
			props: { onSave }
		});

		await vi.waitFor(() => expect(apiMock.listLibraryFolderOptions).toHaveBeenCalledTimes(3));
		expect(apiMock.listLibraryFolderOptions).toHaveBeenNthCalledWith(1, undefined);
		expect(apiMock.listLibraryFolderOptions).toHaveBeenNthCalledWith(2, '/');
		expect(apiMock.listLibraryFolderOptions).toHaveBeenNthCalledWith(3, '/data');
		expect(document.querySelector('[role="treeitem"]')?.textContent?.trim()).toBe('/');
		expect(selectedPath()).toBe('/data/media');

		folderExpandButton('/data/media/movies').click();
		await vi.waitFor(() =>
			expect(apiMock.listLibraryFolderOptions).toHaveBeenCalledWith('/data/media/movies')
		);
		folderRow('/data/media/movies').click();
		await vi.waitFor(() => expect(selectedPath()).toBe('/data/media/movies'));

		createButton().click();
		const input = await vi.waitFor(() => {
			const node = document.querySelector('input[aria-label="New folder name"]');
			expect(node).not.toBeNull();
			return node;
		});
		if (!input || !('value' in input)) throw new Error('New folder input not found');
		input.value = 'New';
		input.dispatchEvent(new Event('input', { bubbles: true }));
		const confirm = await vi.waitFor(() => {
			const button = document.querySelector('button[aria-label="Save new folder"]');
			if (!(button instanceof HTMLElement)) throw new Error('Save new folder button not found');
			expect(button.hasAttribute('disabled')).toBe(false);
			return button;
		});
		confirm.click();

		await vi.waitFor(() =>
			expect(apiMock.createLibraryFolderOption).toHaveBeenCalledWith('/data/media/movies', 'New')
		);
		await vi.waitFor(() => expect(selectedPath()).toBe('/data/media/movies/New'));
		expect(onSave).not.toHaveBeenCalled();
		const save = document.querySelector('button[form][type="submit"]');
		if (!(save instanceof HTMLElement)) throw new Error('Add and scan button not found');
		save.click();
		expect(onSave).toHaveBeenCalledWith({
			kind: 'movie',
			manual: false,
			path: '/data/media/movies/New'
		});
	});
});

function folderList(currentPath: string, entries: { name: string; path: string }[]) {
	return { currentPath, entries };
}

function folderExpandButton(path: string) {
	const button = folderRow(path)
		.closest('[role="treeitem"]')
		?.querySelector('button[aria-label="Expand folder"]');
	if (!(button instanceof HTMLElement)) throw new Error(`Expand button for ${path} not found`);
	return button;
}

function folderRow(path: string) {
	const button = [...document.querySelectorAll('button[data-folder-row]')].find(
		(element) => element.getAttribute('data-folder-row') === path
	);
	if (!(button instanceof HTMLElement)) throw new Error(`Folder row for ${path} not found`);
	return button;
}

function createButton() {
	const button = [...document.querySelectorAll('button')].find((element) =>
		element.textContent?.includes('Create folder')
	);
	if (!button) throw new Error('Create folder button not found');
	return button;
}

function selectedPath() {
	return [...document.querySelectorAll('strong')].find((element) =>
		element.textContent?.includes('/data')
	)?.textContent;
}
