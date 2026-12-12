import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import {
	componentSources,
	assemblyRun
} from '$lib/components/rendered/media/mediaComponentAssemblyTestData';
import MediaComponentAssemblySection from '../detail/assembly/MediaComponentAssemblySection.svelte';
import MediaSeriesSeasons from '../series/MediaSeriesSeasons.svelte';
import PersonTimelineControls from '../person-detail/PersonTimelineControls.svelte';
import ReleaseMatchInfo from '../release-display/ReleaseMatchInfo.svelte';
import ReleaseGrabActions from '../release-display/ReleaseGrabActions.svelte';
import { candidate, series } from './mediaTestValues';

vi.mock('$lib/features/settings/resources/filePolicies.svelte', () => ({
	createFileNamingResource: () => ({ query: { data: undefined } })
}));

const button = (name: string | RegExp) => page.getByRole('button', { name });
async function activate(name: string | RegExp) {
	button(name).element().focus();
	await userEvent.keyboard('{Enter}');
}

describe('media detail actions', () => {
	it('keeps season and episode monitoring independent from expansion and search', async () => {
		const onSaveOptions = vi.fn();
		const onAutoSearch = vi.fn();
		const onDeleteFile = vi.fn();
		mountAction(MediaSeriesSeasons, {
			item: series,
			canManage: true,
			activities: [],
			languages: [],
			qualityProfiles: [],
			libraryFolders: [],
			onSaveOptions,
			onAutoSearch,
			onDeleteFile,
			onSearchSubtitle: vi.fn(),
			onGrabSubtitle: vi.fn(),
			onDeleteSubtitle: vi.fn(),
			onUpdateSubtitle: vi.fn(),
			onDeleteFileTrack: vi.fn(),
			onGrabRelease: vi.fn()
		});
		await activate(/Season 1 not monitored/);
		expect(onSaveOptions).toHaveBeenCalledWith(
			series,
			expect.objectContaining({ seasonMonitored: true })
		);
		await activate('Automatic season search');
		expect(onAutoSearch).toHaveBeenCalledWith(series);
		const disclosure = button(/^Season 1 (?!not monitored)/);
		await expect.element(disclosure).toHaveAttribute('aria-expanded', 'false');
		await disclosure.click();
		await activate(/Pilot not monitored/);
		expect(onSaveOptions).toHaveBeenLastCalledWith(
			series,
			expect.objectContaining({ monitorEpisodeNumber: 1, episodeMonitored: true })
		);
		await activate('Delete file');
		await expect
			.element(page.getByRole('dialog', { name: 'Delete file' }))
			.toHaveTextContent('The.Crossing.S01E01.mkv');
		expect(onDeleteFile).not.toHaveBeenCalled();
		await button(/^Delete$/).click();
		expect(onDeleteFile).toHaveBeenCalledWith(series, series.filePaths[0]);
	});

	it('blocks assembly until a pending audio decision is reviewed', async () => {
		const item = { ...series, componentSources: componentSources('pending') };
		const onReview = vi.fn();
		mountAction(MediaComponentAssemblySection, {
			item,
			canManage: true,
			onReview,
			onAssemble: vi.fn()
		});
		await expect.element(button('Start assembly')).toBeDisabled();
		await activate('Approve compatibility');
		expect(onReview).toHaveBeenCalledWith(
			item,
			item.componentSources[1],
			'decision-audio',
			'approved'
		);
	});

	it('announces a failed assembly and retries only with approved artifacts', async () => {
		const item = {
			...series,
			componentSources: componentSources('approved'),
			assemblyRuns: [assemblyRun({ status: 'failed', errorMessage: 'Mux error' })]
		};
		const onAssemble = vi.fn();
		mountAction(MediaComponentAssemblySection, {
			item,
			canManage: true,
			onReview: vi.fn(),
			onAssemble
		});
		await expect.element(page.getByRole('alert')).toHaveTextContent('Mux error');
		await activate('Retry assembly');
		expect(onAssemble).toHaveBeenCalledWith(item, 'source-base', ['artifact-audio']);
	});

	it('sends timeline steps and jumps to separate handlers', async () => {
		const onStep = vi.fn();
		const onEdge = vi.fn();
		mountAction(PersonTimelineControls, { onStep, onEdge });
		for (const direction of ['to beginning', 'left', 'right', 'to end']) {
			await activate('Scroll timeline ' + direction);
		}
		expect(onStep.mock.calls).toEqual([[-1], [1]]);
		expect(onEdge.mock.calls).toEqual([[-1], [1]]);
	});
});

describe('release decisions', () => {
	it('opens decision details on keyboard focus and dismisses them with Escape', async () => {
		mountAction(ReleaseMatchInfo, { info: candidate.match, mediaType: series.type });
		await userEvent.keyboard('{Tab}');
		const trigger = button('Release warning');
		await expect.element(trigger).toHaveFocus();
		expect(trigger.element().textContent?.trim()).toBe('');
		const tooltip = page.getByRole('tooltip');
		await expect.element(tooltip).toHaveTextContent('Unexpected audio language');
		await expect.element(tooltip).toHaveTextContent('The Crossing');
		await expect.element(tooltip).toHaveTextContent('Surround');
		await userEvent.keyboard('{Escape}');
		await expect.element(tooltip).not.toBeInTheDocument();
	});

	it('distinguishes a normal grab from a manual override', async () => {
		const onGrab = vi.fn();
		mountAction(ReleaseGrabActions, { item: series, release: candidate, onGrab });
		await activate('Grab release');
		await activate('Grab with override');
		expect(onGrab.mock.calls).toEqual([
			[series, candidate],
			[series, candidate, true]
		]);
	});

	it('suppresses automatic grabbing on mismatches and blocks overrides while queueing', async () => {
		const release = { ...candidate, match: { ...candidate.match, severity: 'error' as const } };
		mountAction(ReleaseGrabActions, {
			item: series,
			release,
			grabbingKey: series.id + ':' + release.id,
			onGrab: vi.fn()
		});
		await expect.element(button('Grab release')).not.toBeInTheDocument();
		await expect.element(button('Grab with override')).toBeDisabled();
	});
});
