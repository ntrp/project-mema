import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction, mountComponent } from '$lib/components/shared/actions/actionTestHarness';
import FileDeleteSettings from '../library/FileDeleteSettings.svelte';
import TemplateTokenTextarea from '../library/TemplateTokenTextarea.svelte';
import LibraryScanMatchCell from '../library/scan/LibraryScanMatchCell.svelte';
import type { MatchDraft } from '../library/scan/libraryScanImport';
import type { MediaSearchResult, LibraryScanItem } from '$lib/settings/types';

const policy = vi.hoisted(() => ({ refetch: vi.fn(), mutateAsync: vi.fn() }));
vi.mock('$lib/features/settings/resources/filePolicies.svelte', () => ({
	createFileDeleteResource: () => ({ query: policy, save: policy })
}));

describe('Library settings', () => {
	it('blocks outside paths, saves a valid recycle policy and reloads the server value', async () => {
		policy.refetch.mockResolvedValue({ data: { mode: 'keep', recycleFolder: '.server' } });
		policy.mutateAsync.mockImplementation(async (value) => value);
		mountAction(FileDeleteSettings, {});
		const folder = page.getByLabelText('Recycle folder');
		await expect.element(folder).toHaveValue('.server');
		await page.getByLabelText('Mode').click();
		await page.getByRole('option', { name: 'Move to recycle folder' }).click();
		await folder.fill('../outside');
		const save = page.getByRole('button', { name: 'Save policy' });
		await expect.element(save).toBeDisabled();
		await expect.element(folder).toHaveAttribute('aria-invalid', 'true');
		await expect.element(page.getByRole('alert')).toHaveTextContent('hidden relative folder');
		await folder.fill('.trash/old');
		await save.click();
		expect(policy.mutateAsync).toHaveBeenCalledWith({
			mode: 'recycle',
			recycleFolder: '.trash/old'
		});
		await page.getByRole('button', { name: 'Reload' }).click();
		await expect.element(folder).toHaveValue('.server');
	});

	it('navigates and dismisses token suggestions and completes a name at the caret', async () => {
		let value = $state('');
		mountAction(TemplateTokenTextarea, {
			get value() {
				return value;
			},
			onChange: (next) => {
				value = next;
			}
		});
		const field = page.getByRole('textbox');
		await field.fill('Film - {release');
		await expect.element(page.getByText('release_title', { exact: true })).toBeVisible();
		await userEvent.keyboard('{ArrowDown}{ArrowUp}{Escape}');
		expect(page.getByText('release_title', { exact: true }).query()).toBeNull();
		await expect.element(field).toHaveValue('Film - {release');
		await field.fill('Film - {movie_ti');
		await userEvent.keyboard('{Enter}');
		await expect.element(field).toHaveValue('Film - {movie_title}');
		expect(document.activeElement).toBe(field.element());
		await field.fill('Film - {year');
		await userEvent.keyboard('{Tab}');
		await expect.element(field).toHaveValue('Film - {year}');
		await field.fill('Film - {movie_ti');
		await page.getByRole('button', { name: /movie_title/ }).click();
		await expect.element(field).toHaveValue('Film - {movie_title}');
		expect(document.activeElement).toBe(field.element());
	});

	it('returns focus to manual search and lets the keyboard pick a match or abandon the edit', async () => {
		const item = { fileName: 'Film.mkv', detectedTitle: 'Film' } as LibraryScanItem;
		const result = {
			id: '1',
			title: 'Film',
			year: 2025,
			type: 'movie',
			overview: 'A story'
		} as MediaSearchResult;
		const draft = $state<MatchDraft>({
			selected: false,
			query: 'original',
			mediaKind: 'movie',
			metadataProviderId: 'provider',
			results: [],
			searching: false,
			searched: false,
			qualityProfileId: 'profile',
			monitorMode: 'only_media',
			minimumAvailability: 'released',
			seriesType: 'standard',
			removeDuplicate: false
		});
		const onSelect = vi.fn();
		const onSearch = vi.fn(() => {
			draft.searched = true;
			draft.results = draft.query === 'Film 2025' ? [result] : [];
		});
		mountComponent(LibraryScanMatchCell, { item, draft, onSearch, onSelect });
		const search = page.getByLabelText('Search manually for Film.mkv');
		const edit = page.getByRole('button', { name: 'No match' });
		await edit.click();
		await expect.element(search).toHaveValue('Film');
		expect(document.activeElement).toBe(search.element());
		await search.fill('Unknown');
		await expect.element(page.getByText('No results')).toBeVisible();
		search.element().blur();
		await expect.element(edit).toBeVisible();
		expect(draft.query).toBe('original');
		await edit.click();
		await search.fill('Film 2025');
		await expect.element(page.getByText('A story')).toBeVisible();
		await userEvent.keyboard('{Tab}{Enter}');
		expect(onSelect).toHaveBeenCalledWith(item, result);
	});
});
