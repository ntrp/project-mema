import { describe, expect, it, vi } from 'vitest';

import MediaFileDetailsAccordion from '$lib/components/app/media/files/MediaFileDetailsAccordion.svelte';
import MediaFileSummary from '$lib/components/app/media/files/MediaFileSummary.svelte';
import { missingRow } from '$lib/components/app/media/files/mediaFiles';
import { renderWithTooltip } from '$lib/components/rendered/renderHelpers';
import { detailedFileRow } from './mediaFileFixtures';

describe('rendered media file summary (SCN-MEDIA-004)', () => {
	it('renders missing file search actions without delete affordance', () => {
		const { body } = renderWithTooltip(MediaFileSummary, {
			mediaItemId: 'media-1',
			mediaTitle: 'Scenario Movie',
			row: missingRow('movie-missing', 'Scenario Movie'),
			canManage: true,
			searching: false,
			fileLabel: 'Movie file',
			missingLabel: 'No matched file for this movie',
			onAutoSearch: vi.fn(),
			onManualSearch: vi.fn(),
			onDelete: vi.fn()
		});

		expect(body).toContain('Missing file');
		expect(body).toContain('No matched file for this movie');
		expect(body).toContain('Subtitles');
		expect(body).toContain('Other files');
		expect(body).toContain('No other files present.');
		expect(body).toContain('Missing');
		expect(body).toContain('Automatic search');
		expect(body).toContain('Manual search');
		expect(body).not.toContain('Delete file');
		expect(body).not.toContain('Formats');
	});

	it('shows container remux on the file overview row', () => {
		const row = detailedFileRow();
		row.requirements = {
			...row.requirements!,
			video: { state: 'satisfied', label: 'Ok', details: ['Video requirements met'] },
			container: {
				state: 'pending',
				label: 'Pending',
				details: ['Container does not meet the profile target']
			}
		};

		const summary = renderWithTooltip(MediaFileSummary, {
			mediaItemId: 'media-1',
			mediaTitle: 'Scenario Movie',
			row,
			canManage: true,
			searching: false,
			onAutoSearch: vi.fn(),
			onManualSearch: vi.fn(),
			onDelete: vi.fn()
		}).body;
		const details = renderWithTooltip(MediaFileDetailsAccordion, { row, canManage: true }).body;

		expect(summary).toContain('Remux container');
		expect(summary).toContain('Pending');
		expect(details).not.toContain('Remux container');
	});

	it('hides the container badge when the container is ok', () => {
		const summary = renderWithTooltip(MediaFileSummary, {
			mediaItemId: 'media-1',
			mediaTitle: 'Scenario Movie',
			row: detailedFileRow(),
			canManage: true,
			searching: false,
			onAutoSearch: vi.fn(),
			onManualSearch: vi.fn(),
			onDelete: vi.fn()
		}).body;

		expect(summary).not.toContain('Container requirements met');
		expect(summary).not.toContain('Remux container');
	});

	it('renders compact requirement states in file summaries', () => {
		const { body } = renderWithTooltip(MediaFileSummary, {
			mediaItemId: 'media-1',
			mediaTitle: 'Scenario Movie',
			row: detailedFileRow(),
			canManage: true,
			searching: false,
			fileLabel: 'Movie file',
			missingLabel: 'No matched file for this movie',
			onAutoSearch: vi.fn(),
			onManualSearch: vi.fn(),
			onDelete: vi.fn()
		});

		expect(body).toContain('Subtitles');
		expect(body).toContain('Audio');
		expect(body).toContain('Other files');
		expect(body).toContain('poster.jpg');
		expect(body).toContain('Missing');
		expect(body).toContain('text-success');
		expect(body).toContain('text-warning');
		expect(body).toContain('text-danger');
		expect(body).toContain('Video track satisfies the profile target.');
		expect(body).toContain('Missing expected audio track');
		expect(body).toContain('Missing expected external subtitle: japanese');
		expect(body).not.toContain('>Video</strong>');
		expect(body).not.toContain('>Audio</strong>');
		expect(body).not.toContain('>Subtitles</strong>');
		expect(body).not.toContain('Other File');
		expect(body).not.toContain('Formats');
		expect(summaryOrder(body)).toEqual(['File', 'Size', 'Quality', 'Score', 'Status']);
	});

	it('renders status icon tooltips with a list per track', () => {
		const base = detailedFileRow();
		const row = {
			...base,
			tracks: base.tracks.map((track) =>
				track.type === 'audio'
					? {
							...track,
							state: {
								visualState: 'partial' as const,
								statusLabel: 'Partial',
								details: [
									'Audio codec does not meet the profile target',
									'Audio channels do not meet the profile target'
								]
							}
						}
					: track
			),
			missingTracks: [],
			requirements: {
				...base.requirements!,
				audio: {
					state: 'partial' as const,
					label: 'Partial',
					details: ['Audio track does not meet the profile target']
				}
			}
		};

		const { body } = renderWithTooltip(MediaFileSummary, {
			mediaItemId: 'media-1',
			mediaTitle: 'Scenario Movie',
			row,
			canManage: true,
			searching: false,
			onAutoSearch: vi.fn(),
			onManualSearch: vi.fn(),
			onDelete: vi.fn()
		});

		expect(body).toContain('Audio track 1 - English');
		expect(body).toContain('Audio codec does not meet the profile target');
		expect(body).toContain('Audio channels do not meet the profile target');
	});
});

function summaryOrder(body: string) {
	return ['File', 'Size', 'Quality', 'Score', 'Status'].sort(
		(left, right) => body.indexOf(left) - body.indexOf(right)
	);
}
