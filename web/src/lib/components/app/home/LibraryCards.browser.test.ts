import { describe, it, expect, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import MediaItemList from './MediaItemList.svelte';
import WantedMediaTable from './WantedMediaTable.svelte';
import MovieDiscoverResults from '../discovery/movies/MovieDiscoverResults.svelte';
import type { MediaItem } from '$lib/settings/types';

const item = {
	id: '1',
	type: 'movie',
	title: 'Crossing',
	year: 2026,
	status: 'missing',
	monitored: true,
	monitorMode: 'only_media',
	minimumAvailability: 'released',
	externalProvider: 'tmdb',
	externalId: '45'
} as MediaItem;

describe('Library cards', () => {
	it('links to the local detail and names the availability status without relying on color', async () => {
		mountAction(MediaItemList, {
			mediaType: 'movie',
			items: [
				item,
				{ ...item, id: '2', title: 'Orbit', status: 'downloading' },
				{ ...item, id: '3', title: 'Signal', status: 'downloaded' }
			]
		});
		const link = page.getByRole('link', { name: 'Open Crossing details' });
		await expect.element(link).toHaveAttribute('href', '/movies/1');
		await expect.element(link).toHaveAccessibleDescription('Missing');
		await expect.element(page.getByText('Downloading')).toBeVisible();
		await expect.element(page.getByText('Downloaded', { exact: true })).toBeVisible();
	});
	it('activates the correct automatic search from the keyboard', async () => {
		const onFindReleases = vi.fn();
		mountAction(WantedMediaTable, {
			items: [item],
			languages: [],
			canManage: true,
			onFindReleases,
			onGrabRelease: vi.fn()
		});
		page.getByRole('button', { name: 'Automatic search Crossing' }).element().focus();
		await userEvent.keyboard('{Enter}');
		expect(onFindReleases).toHaveBeenCalledWith(item, expect.any(String));
	});
	it('distinguishes different titles without external IDs and reports local matches', async () => {
		mountAction(MovieDiscoverResults, {
			mediaItems: [{ ...item, externalId: undefined }],
			results: [
				{ title: 'Other', type: 'movie' },
				{ title: 'Crossing', type: 'movie', year: 2026 }
			],
			blacklist: [],
			loading: false,
			loadingMore: false,
			hasSearched: true,
			actionLabel: 'Add',
			canManage: true,
			onAdd: vi.fn(),
			onBlacklist: vi.fn()
		});
		expect(page.getByText('In library').all()).toHaveLength(1);
		await expect.element(page.getByRole('button', { name: 'Add — Other' })).toBeInTheDocument();
	});
	it('uses the series label in the empty results state', async () => {
		mountAction(MovieDiscoverResults, {
			mediaLabel: 'series',
			mediaItems: [],
			results: [],
			blacklist: [],
			loading: false,
			loadingMore: false,
			hasSearched: true,
			actionLabel: 'Add',
			canManage: false,
			onAdd: vi.fn(),
			onBlacklist: vi.fn()
		});
		await expect.element(page.getByRole('heading', { name: 'No series found' })).toBeVisible();
	});
});
