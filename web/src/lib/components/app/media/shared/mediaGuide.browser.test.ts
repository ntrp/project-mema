import { createRawSnippet } from 'svelte';
import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { tag } from '$lib/components/rendered/appShellTestValues';
import MediaSeasonPanel from '../series/MediaSeasonPanel.svelte';
import MediaTagSelector from '../actions/MediaTagSelector.svelte';
import MediaFileSummary from '../files/MediaFileSummary.svelte';
import { missingRow } from '../files/mediaFiles';
import MediaFileFulfillmentActions from '../files/MediaFileFulfillmentActions.svelte';
import MediaFileDetailStateBadge from '../files/details/MediaFileDetailStateBadge.svelte';
import ReleaseSearchStatusLog from '../release-search/ReleaseSearchStatusLog.svelte';
import ReleaseSearchFilters from '../release-search/ReleaseSearchFilters.svelte';
import { defaultReleaseFilters } from '../release-display/releaseSearchResults';

function button(name: string | RegExp) {
	return page.getByRole('button', { name });
}

describe('media controls', () => {
	it('keeps focus on the disclosure while opening and closing search history', async () => {
		mountAction(ReleaseSearchStatusLog, {
			messages: [
				{ id: 'one', timestamp: '10:10', message: 'Request', resultMessage: 'OK', durationMs: 21 },
				{ id: 'two', timestamp: '10:11', message: 'Ready', cacheHit: true }
			]
		});
		const toggle = button(/Search log/);
		toggle.element().focus();
		await userEvent.keyboard('{Enter}');
		const history = page.getByRole('log', { name: 'Search history' });
		await expect.element(history).toHaveTextContent('Request');
		await expect.element(history).toHaveTextContent('cache hit');
		await expect.element(toggle).toHaveFocus();
		await userEvent.keyboard(' ');
		await expect.element(history).not.toBeInTheDocument();
	});

	it('identifies protocol and numeric bounds separately and passes the selected filter', async () => {
		const onChange = vi.fn();
		mountAction(ReleaseSearchFilters, {
			filters: defaultReleaseFilters(),
			qualityOptions: ['720p'],
			onChange,
			onReset: vi.fn()
		});
		await button('Protocol').click();
		await page.getByRole('option', { name: 'TORRENT' }).click();
		expect(onChange).toHaveBeenCalledWith({ ...defaultReleaseFilters(), source: 'torrent' });
		await page.getByRole('spinbutton', { name: 'Minimum Size GiB' }).fill('3');
		expect(onChange).toHaveBeenCalledWith(expect.objectContaining({ minSize: '3' }));
	});

	it('exposes selected tags and names the removal action', async () => {
		mountAction(MediaTagSelector, {
			tags: [tag({ name: 'Priority' })],
			selectedTags: ['Priority']
		});
		const priority = button(/^Priority$/);
		await expect.element(priority).toHaveAttribute('aria-pressed', 'true');
		await button('Remove Priority').click();
		await expect.element(priority).toHaveAttribute('aria-pressed', 'false');
		await priority.click();
		await expect.element(button('Remove Priority')).toBeInTheDocument();
	});

	it('separates season controls from the keyboard disclosure', async () => {
		mountAction(MediaSeasonPanel, {
			summary: '4 episodes',
			tone: 'active',
			title: createRawSnippet(() => ({ render: () => '<span>Season 1</span>' })),
			leading: createRawSnippet(() => ({ render: () => '<button>Monitor</button>' })),
			children: createRawSnippet(() => ({ render: () => '<div>First episode</div>' }))
		});
		const toggle = button(/Season 1/);
		await button('Monitor').click();
		await expect.element(toggle).toHaveAttribute('aria-expanded', 'false');
		toggle.element().focus();
		await userEvent.keyboard(' ');
		await expect.element(page.getByText('First episode')).toBeVisible();
		await expect.element(toggle).toHaveAttribute('aria-expanded', 'true');
	});

	it('keeps file actions separate from the file details disclosure', async () => {
		const onAutoSearch = vi.fn();
		mountAction(MediaFileSummary, {
			mediaItemId: 'item',
			mediaTitle: 'Arrival',
			canManage: true,
			searching: false,
			row: {
				...missingRow('file', 'Arrival'),
				exists: true,
				path: '/movies/Arrival.mkv',
				relativePath: 'Arrival.mkv'
			},
			onAutoSearch,
			onManualSearch: vi.fn(),
			onDelete: vi.fn()
		});
		const toggle = button(/Arrival.mkv/);
		const search = button('Automatic search');
		expect(toggle.element().contains(search.element())).toBe(false);
		search.element().focus();
		await userEvent.keyboard('{Enter}');
		expect(onAutoSearch).toHaveBeenCalledOnce();
		await expect.element(toggle).toHaveAttribute('aria-expanded', 'false');
		toggle.element().focus();
		await userEvent.keyboard('{Space}');
		await expect.element(toggle).toHaveAttribute('aria-expanded', 'true');
	});

	it('offers container explanations on keyboard focus', async () => {
		mountAction(MediaFileDetailStateBadge, {
			container: { state: 'pending', label: 'Pending', details: ['Waiting for remux'] }
		});
		await userEvent.keyboard('{Tab}');
		await expect.element(button('Pending')).toHaveFocus();
		await expect.element(page.getByRole('tooltip')).toHaveTextContent('Waiting for remux');
	});

	it('shows the audio icon and submits the right track for keyboard actions', async () => {
		const onFulfillmentAction = vi.fn();
		mountAction(MediaFileFulfillmentActions, {
			canManage: true,
			onFulfillmentAction,
			row: {
				key: 'a',
				type: 'audio',
				language: 'English',
				languageId: 'eng',
				trackNumber: '1',
				trackId: 'track1',
				description: 'DTS',
				visualState: 'partial',
				details: ['Codec mismatch']
			}
		});
		const action = button('Transcode audio').element();
		expect(action.querySelector('svg.lucide-music')).toBeTruthy();
		action.focus();
		await userEvent.keyboard('{Enter}');
		expect(onFulfillmentAction).toHaveBeenCalledWith(
			expect.objectContaining({ operation: 'audio_transcode', trackId: 'track1' })
		);
	});
});
