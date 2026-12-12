import { flushSync } from 'svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { time, button, activate, systemProps, mountSystem } from './systemHarness';
import SystemGeneralSettings from '../SystemGeneralSettings.svelte';

const calls = vi.hoisted(() => ({
	refresh: vi.fn(),
	saveEvents: vi.fn(),
	saveLevel: vi.fn(),
	download: vi.fn(),
	saveFiles: vi.fn()
}));
vi.mock('$lib/features/system/statusQuery.svelte', () => ({
	createSystemStatusQuery: () => ({
		data: {
			version: '0.3',
			commit: 'abcdef',
			databaseType: 'SQLite',
			databaseVersion: '3',
			license: 'MIT',
			sourceLocation: 'https://example.org/source'
		},
		error: new Error('Refresh failed'),
		refetch: calls.refresh
	})
}));
vi.mock('../logs/api', () => ({ downloadSystemLogFile: calls.download }));
vi.mock('$lib/features/settings/resources/systemGeneral.svelte', () => {
	function resource(data: unknown, mutateAsync: unknown) {
		return { query: { refetch: async () => ({ data }) }, save: { mutateAsync } };
	}
	return {
		createEventSettingsResource: () => resource({ retentionDays: 5 }, calls.saveEvents),
		createLogFileSettingsResource: () =>
			resource(
				{ enabled: false, directory: '/logs', retentionDays: 4, effectiveDirectory: '/logs' },
				calls.saveFiles
			),
		createLogLevelResource: () => resource({ level: 'info' }, calls.saveLevel),
		createLogFilesQuery: () => ({
			data: [{ name: 'mema.log', sizeBytes: 2048, modifiedAt: '2026-07-03T00:00:00Z' }]
		})
	};
});

afterEach(() => {
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

it('keeps the previous system details accessible after a failed refresh', async () => {
	mountSystem(systemProps('status'));
	await expect.element(page.getByRole('alert')).toHaveTextContent('Refresh failed');
	await expect.element(page.getByText('0.3 (abcdef)')).toBeVisible();
	await expect
		.element(page.getByRole('link', { name: 'https://example.org/source' }))
		.toHaveAttribute('rel', 'noreferrer');
	await activate('Refresh');
	expect(calls.refresh).toHaveBeenCalledOnce();
});

it('submits event and file retention independently, announcing an error before a retry', async () => {
	calls.saveEvents
		.mockRejectedValueOnce(new Error('Invalid retention'))
		.mockResolvedValueOnce({ retentionDays: 12 });
	calls.saveFiles.mockImplementation(async (value) => ({ ...value, effectiveDirectory: '/new' }));
	mountAction(SystemGeneralSettings, {});
	const days = page.getByRole('spinbutton', { name: 'Event retention days' });
	await expect.element(days).toHaveValue(5);
	await days.fill('12');
	await userEvent.keyboard('{Enter}');
	await expect.element(page.getByRole('alert')).toHaveTextContent('Invalid retention');
	await userEvent.keyboard('{Enter}');
	await expect.element(page.getByText('General settings saved')).toBeVisible();
	expect(calls.saveEvents).toHaveBeenCalledWith({ retentionDays: 12 });
	await page.getByRole('switch', { name: 'Write logs to files' }).click();
	await page.getByRole('textbox', { name: 'Log directory' }).fill('/new');
	await userEvent.keyboard('{Enter}');
	expect(calls.saveFiles).toHaveBeenCalledWith({
		enabled: true,
		directory: '/new',
		retentionDays: 4
	});
});

class LogSource extends EventTarget {
	static current: LogSource;
	constructor() {
		super();
		LogSource.current = this;
	}
	close = vi.fn();
	emit(type: string, data: unknown) {
		this.dispatchEvent(new MessageEvent(type, { data: JSON.stringify({ data }) }));
	}
}
function openLogs() {
	vi.stubGlobal('EventSource', LogSource);
	mountSystem(systemProps('logs'));
	flushSync();
	return LogSource.current;
}

it('announces stream connection, changes verbosity, and clears only after confirmation', async () => {
	calls.saveLevel.mockResolvedValue({ level: 'error' });
	const source = openLogs();
	source.dispatchEvent(new Event('open'));
	source.emit('system.log.level', { level: 'warn' });
	for (const level of ['debug', 'info', 'warn', 'error']) {
		source.emit('system.log', {
			id: level,
			time,
			level,
			message: 'Received ' + level,
			attributes: level === 'error' ? { detail: 'Failed' } : {}
		});
	}
	await expect.element(page.getByRole('status')).toHaveTextContent('Log stream connected');
	await expect.element(button('Log attributes')).toBeVisible();
	await button('Follow logs').click();
	await expect.element(button('Follow logs')).toHaveAttribute('aria-pressed', 'true');
	await page.getByLabelText('Verbosity').click();
	await page.getByRole('option', { name: 'ERROR' }).click();
	expect(calls.saveLevel).toHaveBeenCalledWith('error');
	await button('Clear logs').click();
	await expect.element(page.getByText('Received error')).toBeInTheDocument();
	await page
		.getByRole('dialog', { name: 'Clear logs' })
		.getByRole('button', { name: 'Clear logs' })
		.click();
	await expect.element(page.getByText('Waiting for log entries')).toBeVisible();
	source.dispatchEvent(new Event('error'));
	await expect.element(page.getByRole('status')).toHaveTextContent('Log stream reconnecting');
});

it('announces a failed download and retries the same retained file', async () => {
	calls.download
		.mockRejectedValueOnce(new Error('File moved'))
		.mockResolvedValueOnce(new globalThis.Blob(['log']));
	const click = vi
		.spyOn(globalThis.HTMLAnchorElement.prototype, 'click')
		.mockImplementation(() => {});
	openLogs();
	await expect.element(page.getByText('2.0 KB')).toBeVisible();
	await button('Download').click();
	await expect.element(page.getByRole('alert')).toHaveTextContent('File moved');
	await button('Download').click();
	expect(calls.download).toHaveBeenLastCalledWith('mema.log');
	expect(click).toHaveBeenCalledOnce();
	await expect.element(page.getByRole('alert')).not.toBeInTheDocument();
});
