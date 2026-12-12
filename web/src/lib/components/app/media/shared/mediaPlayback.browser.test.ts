import { describe, expect, it, onTestFinished, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { detailedFileRow } from '$lib/components/rendered/media/files/mediaFileFixtures';
import MediaFileTrackProvenanceIcon from '../files/provenance/MediaFileTrackProvenanceIcon.svelte';
import MediaFileInfoPanel from '../files/preview/MediaFileInfoPanel.svelte';
import MediaFilePreviewModal from '../files/preview/MediaFilePreviewModal.svelte';

const panel = () => page.getByRole('region', { name: 'Media information' });

describe('media playback details', () => {
	it('keeps the player dialog usable when the preview info request fails', async () => {
		const request = vi
			.spyOn(globalThis, 'fetch')
			.mockImplementation(async () => new globalThis.Response(null, { status: 404 }));
		onTestFinished(() => {
			request.mockRestore();
		});
		const row = { ...detailedFileRow(), fileId: 'file-1' };
		const onClose = vi.fn();
		mountAction(MediaFilePreviewModal, {
			mediaItemId: 'movie',
			mediaTitle: 'Scenario Movie',
			row,
			onClose
		});
		const details = page.getByRole('button', { name: 'Media info' });
		await expect
			.element(page.getByRole('dialog', { name: 'Scenario Movie' }))
			.toHaveTextContent(row.relativePath);
		await expect
			.element(page.getByRole('link', { name: 'Play in VLC' }))
			.toHaveAttribute('href', '/api/media/items/movie/files/vlc?fileId=file-1');
		await details.click();
		await expect.element(details).toHaveAttribute('aria-expanded', 'true');
		await expect
			.element(panel().getByRole('alert'), { timeout: 5000 })
			.toHaveTextContent('Could not load media info.');
		await details.click();
		await expect.element(panel()).not.toBeInTheDocument();
		await userEvent.keyboard('{Escape}');
		await expect.poll(() => onClose.mock.calls.length).toBe(1);
	});

	it('labels copied and transcoded streams and includes active subtitles', async () => {
		mountAction(MediaFileInfoPanel, {
			loading: false,
			info: {
				streamingMode: 'transcode',
				deliveryProtocol: 'hls',
				outputVideoCodec: 'copy',
				outputAudioCodec: 'aac',
				containerFormatName: 'Matroska'
			},
			playbackStats: { playing: true, variableBitRate: false, activeSubtitleLabel: 'English SDH' }
		});
		await expect.element(panel()).toHaveTextContent('Matroska');
		await expect.element(panel().getByRole('heading', { name: /Video/ })).toHaveTextContent('copy');
		await expect
			.element(panel().getByRole('heading', { name: /Audio/ }))
			.toHaveTextContent('transcode');
		await expect.element(panel()).toHaveTextContent('English SDH');
	});

	it('reveals source metadata on keyboard focus without opening another view', async () => {
		const provenance = detailedFileRow().tracks.find((track) => track.provenance)?.provenance;
		mountAction(MediaFileTrackProvenanceIcon, { provenance });
		await userEvent.keyboard('{Tab}');
		await expect.element(page.getByRole('button', { name: 'Track provenance' })).toHaveFocus();
		const tooltip = page.getByRole('tooltip');
		await expect.element(tooltip).toHaveTextContent('Scenario.Release');
		await expect.element(tooltip).toHaveTextContent('Scenario Indexer');
		await userEvent.keyboard('{Escape}');
		await expect.element(tooltip).not.toBeInTheDocument();
	});
});
