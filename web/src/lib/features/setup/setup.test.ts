import { goto } from '$app/navigation';
import type { AppShellState } from '$lib/components/app/shell/controller/state.svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { createSetupActions } from './actions';
import type { SetupStatus } from './api';
import {
	activeSetupStep,
	firstIncompleteSetupStep,
	setupAppRoute,
	setupStepFromUrl,
	setupStepUrl
} from './steps';

const { Response } = globalThis;
vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

const fresh: SetupStatus = { bootstrapRequired: false, completed: false, steps: [] };
const roots = { id: 'roots', ok: true, message: 'Ready' };
const tmdb = { id: 'tmdb', ok: false, message: 'Check credentials' };
const skippedIndexer = { id: 'indexer', ok: false, skipped: true, message: 'Skipped' };
const downloadClient = { id: 'downloadClient', ok: true, message: 'Ready' };

function mockFetch() {
	const fetch = vi.fn();
	vi.stubGlobal('fetch', fetch);
	return fetch;
}

afterEach(() => {
	vi.unstubAllGlobals();
	vi.clearAllMocks();
});

it('resumes the first unresolved setup step and loads the explicitly selected step instead', () => {
	expect(firstIncompleteSetupStep(fresh)?.id).toBe('roots');
	expect(setupAppRoute(fresh).settingsSection).toBe('library');
	const status = { ...fresh, steps: [roots, tmdb, skippedIndexer, downloadClient] };
	expect(firstIncompleteSetupStep(status)?.id).toBe('tmdb');
	expect(setupAppRoute(status).settingsSection).toBe('metadata');
	expect(setupAppRoute(status, 'tmdb').settingsSection).toBe('metadata');
	const indexer = new URL('/setup?step=indexer', 'https://mema.test');
	const selected = setupStepFromUrl(indexer);
	expect(setupAppRoute(status, selected).settingsSection).toBe('indexers');
	expect(setupStepUrl(activeSetupStep(status, selected))).toBe('/setup?step=indexer');
	expect(setupStepFromUrl(new URL('/setup?step=unknown', indexer))).toBeUndefined();
	expect(setupAppRoute(status, 'downloadClient').settingsSection).toBe('download-clients');
});

it('uses the setup response to retain failures, resume, finish, and reset', async () => {
	const state = {} as AppShellState;
	const app = createSetupActions(state);
	const failed = { ...fresh, steps: [tmdb] };
	const fetch = mockFetch();
	fetch.mockResolvedValueOnce(Response.json(failed));
	await app.refreshSetup(true);

	fetch.mockResolvedValueOnce(Response.json({ message: 'Try again' }, { status: 503 }));
	await app.advanceSetup('tmdb', false);
	expect(fetch).toHaveBeenLastCalledWith(
		'/api/setup/step',
		expect.objectContaining({ method: 'POST', body: JSON.stringify({ id: 'tmdb', skip: false }) })
	);
	expect(state.setupError).toBe('Try again');
	expect(state.setupStatus).toEqual(failed);

	fetch.mockResolvedValueOnce(Response.json(failed));
	await app.advanceSetup('tmdb', false);
	expect(state.setupError).toBe('');

	const skipped = { ...fresh, steps: [tmdb, skippedIndexer, downloadClient] };
	fetch.mockResolvedValueOnce(Response.json(skipped));
	await app.advanceSetup('indexer', true);
	expect(fetch).toHaveBeenLastCalledWith(
		'/api/setup/step',
		expect.objectContaining({ method: 'POST', body: JSON.stringify({ id: 'indexer', skip: true }) })
	);
	expect(state.setupStatus).toEqual(skipped);
	expect(activeSetupStep(state.setupStatus).id).toBe('roots');

	const finalSteps = [roots, { ...tmdb, ok: true }, skippedIndexer, downloadClient];
	fetch.mockResolvedValueOnce(Response.json({ ...fresh, steps: finalSteps }));
	await app.advanceSetup('roots', false);
	expect(goto).not.toHaveBeenCalled();

	fetch.mockResolvedValueOnce(Response.json({ ...fresh, completed: true, steps: finalSteps }));
	await app.advanceSetup('roots', false);
	expect(state.setupStatus?.completed).toBe(true);
	expect(goto).toHaveBeenCalledWith('/discover');
	fetch.mockResolvedValueOnce(Response.json(fresh));
	await app.resetSetup();
	expect(activeSetupStep(state.setupStatus).id).toBe('roots');
});

it('reloads setup status with an uncached GET after a failed request', async () => {
	const state = { authenticated: true } as AppShellState;
	const app = createSetupActions(state);
	const fetch = mockFetch();
	fetch.mockResolvedValueOnce(Response.json({}, { status: 503 }));
	fetch.mockResolvedValueOnce(Response.json(fresh));
	await app.refreshSetup();
	expect(state.setupError).toContain('503');
	expect(fetch).toHaveBeenLastCalledWith('/api/setup', {
		credentials: 'include',
		cache: 'no-store'
	});
	await app.refreshSetup();
	expect(state.setupStatus).toEqual(fresh);
});
