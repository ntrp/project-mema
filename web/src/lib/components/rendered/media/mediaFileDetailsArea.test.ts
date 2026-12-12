import { describe, expect, it } from 'vitest';

import MediaFileDetailsAccordion from '$lib/components/app/media/files/MediaFileDetailsAccordion.svelte';
import { fileTrackDetailRows } from '$lib/components/app/media/files/mediaFileDetails';
import { provenanceFields } from '$lib/components/app/media/files/provenance/mediaFileTrackProvenance';
import { renderWithTooltip } from '$lib/components/rendered/renderHelpers';
import { detailedFileRow } from './files/mediaFileFixtures';

describe('rendered media file tracks (SCN-MEDIA-004)', () => {
	it('renders media track details, collapsed chapters, and missing expected languages', () => {
		const { body } = renderWithTooltip(MediaFileDetailsAccordion, { row: detailedFileRow() });

		expect(body).toContain('Track Nr.');
		expect(body).toContain('Provenance');
		expect(body).toContain('Actions');
		expect(body).toContain('Video track');
		expect(body).toContain('h264');
		expect(body).toContain('1920x1080');
		expect(body).toContain('Audio track');
		expect(body).toContain('English');
		expect(body).toContain('DTS');
		expect(body).toContain('Track provenance');
		expect(body.match(/aria-label="Track provenance"/g) ?? []).toHaveLength(4);
		expect(body).toContain('Subtitle track');
		expect(body).toContain('Signs');
		expect(body).toContain('Chapter');
		expect(body).toContain('2-21');
		expect(body).toContain('20 chapters');
		expect(body.match(/Delete embedded track/g) ?? []).toHaveLength(4);
		expect(body).not.toContain('Scenario.Movie.2026.1080p.japanese.srt');
		expect(body).not.toContain('Opening');
		expect(body).toContain('German');
		expect(body).toContain('Missing expected audio track');
		expect(body).not.toContain('Source audio');
		expect(body.indexOf('Missing expected audio track')).toBeLessThan(
			body.indexOf('Subtitle track')
		);
		expect(body).toContain('border-t-4');
		expect(body).toContain('[&amp;>td]:border-t-4');
	});

	it('renders missing audio target rows when the profile target is not required', () => {
		const { body } = renderWithTooltip(MediaFileDetailsAccordion, {
			row: {
				...detailedFileRow(),
				missingTracks: [
					{
						key: 'missing-audio-italian',
						type: 'audio' as const,
						language: 'italian',
						description: 'Missing expected audio track',
						state: {
							visualState: 'missing_placeholder' as const,
							statusLabel: 'Missing',
							details: ['Missing expected audio: italian']
						}
					}
				]
			}
		});

		expect(body).toContain('Italian');
		expect(body).toContain('Missing expected audio track');
		expect(body.indexOf('Missing expected audio track')).toBeLessThan(
			body.indexOf('Subtitle track')
		);
		expect(body).toContain('bg-danger/10 text-danger');
	});

	it('keeps raw language ids for fulfillment action payloads', () => {
		const rows = fileTrackDetailRows(detailedFileRow());

		const audio = rows.find((row) => row.type === 'audio' && row.language === 'English');
		const missing = rows.find((row) => row.type === 'audio' && row.missing);

		expect(audio?.languageId).toBe('eng');
		expect(audio?.trackId).toBe('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa');
		expect(missing?.languageId).toBe('german');
	});

	it('shows transcode only when an existing track has a codec mismatch', () => {
		const codecMismatch = detailedFileRow();
		codecMismatch.tracks[1] = {
			...codecMismatch.tracks[1],
			state: {
				visualState: 'partial',
				statusLabel: 'Partial',
				details: ['Audio codec does not meet the profile target']
			}
		};
		const channelMismatch = detailedFileRow();
		channelMismatch.tracks[1] = {
			...channelMismatch.tracks[1],
			state: {
				visualState: 'partial',
				statusLabel: 'Partial',
				details: ['Audio channels do not meet the profile target']
			}
		};

		expect(
			renderWithTooltip(MediaFileDetailsAccordion, {
				row: codecMismatch,
				canManage: true
			}).body
		).toContain('Transcode audio');
		expect(
			renderWithTooltip(MediaFileDetailsAccordion, {
				row: channelMismatch,
				canManage: true
			}).body
		).not.toContain('Transcode audio');
	});

	it('shows video transcode for supported video codec or pixel mismatches', () => {
		const row = detailedFileRow();
		row.tracks[0] = {
			...row.tracks[0],
			id: 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb',
			state: {
				visualState: 'partial',
				statusLabel: 'Partial',
				details: ['Pixel format does not meet the profile target']
			}
		};

		expect(
			renderWithTooltip(MediaFileDetailsAccordion, {
				row,
				canManage: true
			}).body
		).toContain('Transcode video');
	});

	it('shows pending fulfillment actions as busy buttons', () => {
		const row = detailedFileRow();
		row.tracks[1] = {
			...row.tracks[1],
			state: {
				visualState: 'partial',
				statusLabel: 'Partial',
				details: ['Audio codec does not meet the profile target']
			}
		};

		const { body } = renderWithTooltip(MediaFileDetailsAccordion, {
			row,
			canManage: true,
			pendingFulfillmentActionKeys: [
				'audio_transcode|aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa|audio|eng'
			]
		});

		expect(body).toContain('aria-busy="true"');
		expect(body).toContain('animate-spin');
	});

	it('formats all track provenance fields for the tooltip', () => {
		const fields = provenanceFields(detailedFileRow().tracks[1].provenance!);
		const values = fields.map((field) => `${field.label}: ${field.value}`);

		expect(values).toContain('ID: 11111111-1111-1111-1111-111111111111');
		expect(values).toContain('Media item: 22222222-2222-2222-2222-222222222222');
		expect(values).toContain('Component type: audio');
		expect(values).toContain('Component key: audio-source-1');
		expect(values).toContain('Release group: ARR');
		expect(values).toContain('Release name: Scenario.Release');
		expect(values).toContain('Source provider: Scenario Indexer');
		expect(values).toContain('Source file: /downloads/Scenario.Release.mkv');
		expect(values).toContain('Retained source: 33333333-3333-3333-3333-333333333333');
		expect(values).toContain('Source stream: 1');
		expect(values).toContain('Created: 2026-01-02T03:04:05Z');
		expect(values).toContain('Updated: 2026-01-02T04:05:06Z');
		expect(values.join('\n')).toContain('componentAssembly');
	});
});
