import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import type { MediaRequest } from '$lib/settings/types';
import MediaRequestArea from './MediaRequestArea.svelte';

const time = '2026-07-03T00:00:00Z';
const request: MediaRequest = {
	id: 'movie',
	title: 'The Crossing',
	type: 'movie',
	status: 'pending',
	requestedByUserId: 'user',
	requestedByUsername: 'casey',
	monitorMode: 'only_media',
	minimumAvailability: 'released',
	createdAt: time,
	updatedAt: time
};
const folder = { id: 'folder', path: '/media', manual: false, createdAt: time, updatedAt: time };
const common = {
	requests: [request],
	selectedRequestId: request.id,
	canManage: true,
	qualityProfiles: [{ id: 'profile', name: 'HD' }]
};
const approve = () => page.getByRole('button', { name: 'Approve' });

describe('Request approval', () => {
	it('links a request card to its own details', async () => {
		mountAction(MediaRequestArea, {
			...common,
			selectedRequestId: undefined,
			onApprove: vi.fn(),
			libraryFolders: []
		});
		await expect
			.element(page.getByRole('link', { name: 'The Crossing' }))
			.toHaveAttribute('href', '/requests/movie');
	});
	it('explains why approval is unavailable for an incompatible folder', async () => {
		mountAction(MediaRequestArea, {
			...common,
			onApprove: vi.fn(),
			libraryFolders: [{ ...folder, kind: 'series' }]
		});
		await expect
			.element(page.getByRole('status'))
			.toHaveTextContent('Set up a matching library folder');
		await expect.element(approve()).toBeDisabled();
	});
	it('submits the visible search preference and selected folder', async () => {
		const onApprove = vi.fn();
		mountAction(MediaRequestArea, {
			...common,
			onApprove,
			libraryFolders: [{ ...folder, kind: 'movie' }]
		});
		await page.getByRole('checkbox', { name: 'Start searching' }).click();
		await approve().click();
		expect(onApprove).toHaveBeenCalledWith(
			request,
			expect.objectContaining({
				qualityProfileId: 'profile',
				libraryFolderId: 'folder',
				startSearch: false,
				monitorMode: 'only_media'
			})
		);
	});
});
