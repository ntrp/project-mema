import { describe, expect, it, vi } from 'vitest';

import MediaFileOtherFilesPanel from '$lib/components/app/media/files/other-files/MediaFileOtherFilesPanel.svelte';
import { renderWithTooltip } from '$lib/components/rendered/renderHelpers';
import { detailedFileRow } from './mediaFileFixtures';

describe('rendered media file sidecars (SCN-MEDIA-004)', () => {
	it('renders other files with path, type, and subtitle state badges', () => {
		const { body } = renderWithTooltip(MediaFileOtherFilesPanel, {
			row: detailedFileRow(),
			canManage: true,
			onDelete: vi.fn()
		});

		expect(body).toContain('Other files');
		expect(body).toContain('Type');
		expect(body).toContain('Subtype');
		expect(body).toContain('Language');
		expect(body).toContain('Subtitle');
		expect(body).toContain('Metadata');
		expect(body).toContain('Unknown');
		expect(body).toContain('SubRip');
		expect(body).toContain('POSTER');
		expect(body).toContain('BIN');
		expect(body).toContain('Japanese');
		expect(body).toContain('Scenario.Movie.2026.1080p.japanese.srt');
		expect(body).toContain('poster.jpg');
		expect(body).toContain('notes.bin');
		expect(body).toContain('Missing');
		expect(body).not.toContain('Download subtitle');
		expect(body).toContain('bg-danger/10 text-danger');
		expect(otherFilesOrder(body)).toEqual([
			'Other files',
			'Type',
			'Subtype',
			'Language',
			'Actions'
		]);
		expect(body.match(/>Type</g) ?? []).toHaveLength(1);
		expect(body.match(/>Subtype</g) ?? []).toHaveLength(1);
		expect(body.match(/>Language</g) ?? []).toHaveLength(1);
		expect(body.match(/>Actions</g) ?? []).toHaveLength(1);
		expect(body.match(/Delete other file/g) ?? []).toHaveLength(2);
	});

	it('renders an empty other files state', () => {
		const { body } = renderWithTooltip(MediaFileOtherFilesPanel, {
			row: { ...detailedFileRow(), otherFiles: [] },
			canManage: true,
			onDelete: vi.fn()
		});

		expect(body).toContain('Other files');
		expect(body).toContain('No other files present.');
	});

	it('marks detected external subtitles outside the target languages', () => {
		const { body } = renderWithTooltip(MediaFileOtherFilesPanel, {
			row: {
				...detailedFileRow(),
				otherFiles: [
					{
						type: 'subtitle' as const,
						path: '/library/Scenario Movie/Scenario.Movie.2026.1080p.spanish.srt',
						status: 'available' as const,
						language: 'spanish',
						state: {
							visualState: 'unwanted' as const,
							statusLabel: 'Unwanted',
							details: ['Subtitle language is outside enabled profile targets.']
						}
					}
				]
			},
			canManage: true,
			onDelete: vi.fn()
		});

		expect(body).toContain('Spanish');
		expect(body).toContain('bg-warning/10 text-warning');
		expect(body).toContain('Unwanted');
	});

	it('hides auto subtitle search actions for existing subtitle files', () => {
		const { body } = renderWithTooltip(MediaFileOtherFilesPanel, {
			row: {
				...detailedFileRow(),
				otherFiles: [
					{
						type: 'subtitle' as const,
						path: '/library/Scenario Movie/Scenario.Movie.2026.1080p.english.srt',
						status: 'available' as const,
						subtype: 'subrip',
						language: 'english',
						state: {
							visualState: 'matching' as const,
							statusLabel: 'Matching',
							details: ['External subtitle satisfies the subtitle target.']
						}
					}
				]
			},
			canManage: true,
			onDelete: vi.fn()
		});

		expect(body).toContain('Scenario.Movie.2026.1080p.english.srt');
		expect(body).not.toContain('Auto search subtitle');
		expect(body).toContain('Manual search subtitle');
	});

	it('keeps auto subtitle search actions for missing subtitle files', () => {
		const { body } = renderWithTooltip(MediaFileOtherFilesPanel, {
			row: detailedFileRow(),
			canManage: true,
			onDelete: vi.fn()
		});

		expect(body).toContain('Auto search subtitle');
		expect(body).toContain('Manual search subtitle');
	});
});

function otherFilesOrder(body: string) {
	return ['Other files', 'Type', 'Subtype', 'Language', 'Actions'].sort(
		(left, right) => body.indexOf(left) - body.indexOf(right)
	);
}
