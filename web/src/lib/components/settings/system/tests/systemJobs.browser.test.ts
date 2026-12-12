import { beforeEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { systemJobExecution } from '$lib/components/rendered/appShellTestValues';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import type { SystemJobSchedule } from '$lib/settings/types';
import SystemJobsTable from '../jobs/SystemJobsTable.svelte';
import { time, button, activate, systemProps, mountSystem } from './systemHarness';

const jobs = vi.hoisted(() => ({
	overview: vi.fn(),
	history: vi.fn(),
	pause: vi.fn(),
	resume: vi.fn(),
	run: vi.fn(),
	abort: vi.fn(),
	interval: vi.fn(),
	logs: vi.fn(),
	retention: vi.fn()
}));
vi.mock('$lib/features/settings/resources/systemJobs.svelte', () => ({
	createSystemJobsOperations: () => jobs
}));
vi.mock('$lib/app/realtime/appEventSource', () => ({
	subscribeToAppEvent: () => vi.fn(),
	subscribeToAppEventSourceStatus: () => vi.fn()
}));

const schedule: SystemJobSchedule = {
	id: 'sync',
	name: 'RSS sync',
	description: 'Check feeds',
	category: 'release_search',
	kind: 'rss',
	queue: 'feeds',
	intervalSeconds: 900,
	intervalConfigurable: true,
	historyPolicy: 'routine',
	automatic: true,
	manualActionAvailable: true,
	enabled: true,
	paused: false,
	activeStatus: '',
	activeProgressLabel: '',
	activeInfoMessage: '',
	activeProgressData: {},
	lastStatus: '',
	createdAt: time,
	updatedAt: time
};
const queued = systemJobExecution({
	riverJobId: 33,
	kind: 'Catalog update',
	progressPercent: 40,
	progressLabel: 'Scanning'
});
const completed = systemJobExecution({
	riverJobId: 15,
	kind: 'Folder scan',
	status: 'completed',
	historyPolicy: 'routine'
});
const historySettings = { retentionDays: 30, routineRetentionHours: 24 };

beforeEach(() => {
	vi.clearAllMocks();
	jobs.overview.mockResolvedValue({
		schedules: [schedule],
		oneShotJobs: [queued],
		historySettings
	});
	jobs.history.mockResolvedValue({ executions: [completed], hasMore: false });
	jobs.pause.mockResolvedValue({ ...schedule, paused: true, enabled: false });
	jobs.resume.mockResolvedValue(schedule);
	jobs.run.mockResolvedValue({
		...schedule,
		activeRiverJobId: 42,
		activeStatus: 'running',
		activeProgressPercent: 10
	});
	jobs.interval.mockResolvedValue({ ...schedule, intervalSeconds: 120 });
	jobs.logs.mockResolvedValue([
		{ id: 1, severity: 'info', message: 'Scan complete', createdAt: time, data: { files: 7 } }
	]);
	jobs.retention.mockImplementation(async (value) => value);
});

it('edits an interval and controls the active schedule without duplicate runs', async () => {
	mountSystem(systemProps('jobs'));
	await expect.element(button('Save interval')).toBeDisabled();
	await page.getByRole('spinbutton', { name: 'Interval seconds for RSS sync' }).fill('120');
	await activate('Save interval');
	expect(jobs.interval).toHaveBeenCalledWith('sync', 120);
	await button('Disable automatic job').click();
	await button('Enable automatic job').click();
	expect(jobs.pause).toHaveBeenCalledWith('sync');
	expect(jobs.resume).toHaveBeenCalledWith('sync');
	await button('Run schedule now').click();
	await expect.element(button('Run schedule now')).toBeDisabled();
	await button('Abort active run').click();
	await expect.element(page.getByRole('dialog', { name: 'Abort job' })).toHaveTextContent('42');
	await button('Abort').click();
	expect(jobs.abort).toHaveBeenCalledWith(42);
});

it('requires confirmation before aborting the current one-shot job', async () => {
	mountSystem(systemProps('jobs'));
	await button('Abort job').click();
	await userEvent.keyboard('{Escape}');
	expect(jobs.abort).not.toHaveBeenCalled();
	await button('Abort job').click();
	await button('Abort').click();
	expect(jobs.abort).toHaveBeenCalledWith(33);
});

it('filters history, edits retention and opens the correct execution logs', async () => {
	mountSystem(systemProps('jobs'));
	await page.getByRole('spinbutton', { name: 'Retention days', exact: true }).fill('28');
	await button('Save').click();
	expect(jobs.retention).toHaveBeenCalledWith({ ...historySettings, retentionDays: 28 });
	await page.getByRole('checkbox', { name: 'Include routine runs' }).click();
	await page.getByRole('textbox', { name: 'Search' }).fill('scan');
	await vi.waitFor(() =>
		expect(jobs.history).toHaveBeenCalledWith(
			expect.objectContaining({ query: 'scan', includeRoutine: true })
		)
	);
	await page
		.getByRole('row', { name: /Folder scan/ })
		.getByRole('button', { name: 'Show execution logs' })
		.click();
	expect(jobs.logs).toHaveBeenCalledWith(15);
	await expect
		.element(page.getByRole('dialog', { name: 'Execution logs' }))
		.toHaveTextContent('Scan complete');
});

it('only enables cancellation for an active row in the jobs table', async () => {
	const onAbort = vi.fn();
	const job = { ...queued, id: 33 };
	mountAction(SystemJobsTable, { jobs: [job, { ...completed, id: 15 }], onAbort });
	await activate('Abort job');
	expect(onAbort).toHaveBeenCalledWith(job);
});
