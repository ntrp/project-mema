import type { MediaFileRow } from '$lib/components/app/media/files/mediaFiles';

export function detailedFileRow(): MediaFileRow {
	return {
		key: 'file-1',
		path: '/library/Scenario Movie/Scenario.Movie.2026.1080p.mkv',
		relativePath: 'Scenario.Movie.2026.1080p.mkv',
		exists: true,
		videoCodec: 'h264',
		audioInfo: 'DTS',
		size: '5.00 GiB',
		sizeBytes: 5 * 1024 * 1024 * 1024,
		languages: 'English',
		quality: '1080p',
		formats: ['WEB-DL'],
		upgrade: { state: 'current', label: 'Current', reasons: ['At or above upgrade target'] },
		score: 120,
		tracks: [
			{
				type: 'video',
				index: 0,
				codec: 'h264',
				width: 1920,
				height: 1080,
				state: {
					visualState: 'matching',
					statusLabel: 'Matching',
					details: ['Video track satisfies the profile target.']
				}
			},
			{
				id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa',
				type: 'audio',
				index: 1,
				codec: 'DTS',
				language: 'eng',
				channels: 6,
				provenance: {
					id: '11111111-1111-1111-1111-111111111111',
					mediaItemId: '22222222-2222-2222-2222-222222222222',
					componentType: 'audio',
					componentKey: 'audio-source-1',
					releaseGroup: 'ARR',
					releaseName: 'Scenario.Release',
					sourceProvider: 'Scenario Indexer',
					sourceFilePath: '/downloads/Scenario.Release.mkv',
					retainedSourceId: '33333333-3333-3333-3333-333333333333',
					sourceStreamId: 1,
					transformationChain: [{ kind: 'componentAssembly', inputPath: '/downloads/audio.mka' }],
					createdAt: '2026-01-02T03:04:05Z',
					updatedAt: '2026-01-02T04:05:06Z'
				},
				state: {
					visualState: 'matching',
					statusLabel: 'Matching',
					details: ['Audio track satisfies a profile target.']
				}
			},
			{
				type: 'subtitle',
				index: 2,
				codec: 'SRT',
				language: 'eng',
				title: 'Signs',
				state: {
					visualState: 'matching',
					statusLabel: 'Matching',
					details: ['Embedded subtitle satisfies the subtitle target.']
				}
			},
			{
				type: 'subtitle',
				index: 3,
				codec: 'SRT',
				language: 'spa',
				title: 'Spanish',
				state: {
					visualState: 'unwanted',
					statusLabel: 'Unwanted',
					details: ['Subtitle language is outside enabled profile targets.']
				}
			}
		],
		chapters: Array.from({ length: 20 }, (_, index) => ({
			index: index + 1,
			title: index === 0 ? 'Opening' : `Chapter ${index + 1}`,
			startTime: `00:${String(index).padStart(2, '0')}:00`,
			endTime: `00:${String(index + 1).padStart(2, '0')}:00`
		})),
		otherFiles: [
			{
				type: 'subtitle',
				path: '/library/Scenario Movie/Scenario.Movie.2026.1080p.japanese.srt',
				status: 'missing',
				subtype: 'subrip',
				language: 'japanese',
				state: {
					visualState: 'missing_placeholder',
					statusLabel: 'Missing',
					details: ['Missing expected external subtitle: japanese']
				}
			},
			{
				type: 'metadata',
				path: '/library/Scenario Movie/poster.jpg',
				status: 'available',
				subtype: 'poster'
			},
			{
				type: 'unknown',
				path: '/library/Scenario Movie/notes.bin',
				status: 'available',
				subtype: 'bin'
			}
		],
		subtitleSatisfaction: {
			state: 'missing',
			mode: 'mixed',
			wantedLanguages: ['english', 'japanese'],
			matchedLanguages: ['english'],
			missingLanguages: ['japanese']
		},
		missingTracks: [
			{
				key: 'missing-audio-german',
				type: 'audio',
				language: 'german',
				description: 'Missing expected audio track',
				state: {
					visualState: 'missing_placeholder',
					statusLabel: 'Missing',
					details: ['Missing expected audio: german']
				}
			}
		],
		requirements: {
			video: { state: 'satisfied', label: 'Ok', details: ['Video requirements met'] },
			container: { state: 'satisfied', label: 'Ok', details: ['Container requirements met'] },
			audio: { state: 'missing', label: 'Missing', details: ['Missing required audio: German'] },
			subtitles: { state: 'partial', label: 'Partial', details: ['Missing subtitles: Japanese'] }
		}
	};
}
