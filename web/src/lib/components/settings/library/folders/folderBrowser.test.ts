import { describe, expect, it, vi } from 'vitest';
import { listLibraryFolderOptions } from '$lib/settings/api';
import { createFolderBrowser } from './folderBrowser.svelte';

vi.mock('@tanstack/svelte-query', () => ({
	createMutation: vi.fn(),
	useQueryClient: () => ({ fetchQuery: ({ queryFn }: { queryFn: () => unknown }) => queryFn() })
}));
vi.mock('$lib/settings/api', () => ({
	createLibraryFolderOption: vi.fn(),
	listLibraryFolderOptions: vi.fn()
}));

describe('folderBrowser', () => {
	it('reveals a hidden ancestor of the preferred selection and falls back when hidden is turned off', async () => {
		const preferred = '/media/.private/movies';
		const children: Record<string, string[]> = {
			'/': ['/media'],
			'/media': ['/media/.private'],
			'/media/.private': [preferred],
			[preferred]: []
		};
		vi.mocked(listLibraryFolderOptions).mockImplementation(async (currentPath = preferred) => ({
			currentPath,
			entries: children[currentPath].map((path) => ({ name: path.split('/').at(-1)!, path }))
		}));
		const browser = createFolderBrowser();
		await browser.initialize();

		expect(browser.showHidden).toBe(true);
		expect(browser.selectedPath).toBe(preferred);
		expect(browser.visibleNodes.map(({ path }) => path)).toContain(preferred);

		browser.showHidden = false;
		expect(browser.showHidden).toBe(false);
		expect(browser.selectedPath).toBe('/media');
		expect(browser.visibleNodes.map(({ path }) => path)).not.toContain(preferred);

		browser.selectedPath = preferred;
		expect(browser.showHidden).toBe(true);
		expect(browser.selectedPath).toBe(preferred);
	});
});
