import type { components } from '$lib/api/generated/schema';
import type { SetupStepId } from './steps';

export type SetupStatus = components['schemas']['SetupStatus'];

async function setupRequest(path = '', init?: Parameters<typeof globalThis.fetch>[1]) {
	const response = await globalThis.fetch(`/api/setup${path}`, {
		credentials: 'include',
		cache: 'no-store',
		...init
	});
	if (!response.ok) {
		const error = await response.json().catch(() => undefined);
		throw new Error(error?.message || `Setup request failed (${response.status}).`);
	}
	return response;
}

async function readSetupStatus(
	response: Awaited<ReturnType<typeof setupRequest>>,
	authenticated: boolean
) {
	const status: SetupStatus = await response.json();
	if (
		typeof status?.bootstrapRequired !== 'boolean' ||
		(authenticated && (typeof status.completed !== 'boolean' || !Array.isArray(status.steps)))
	) {
		throw new Error('The server did not return setup status.');
	}
	return status;
}

export async function getSetup(authenticated: boolean) {
	return readSetupStatus(await setupRequest(), authenticated);
}

export async function bootstrapSetup(username: string, password: string) {
	await setupRequest('/bootstrap', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ username, password })
	});
}

export async function submitSetupStep(id: SetupStepId, skip: boolean) {
	const response = await setupRequest('/step', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ id, skip } satisfies components['schemas']['SetupStepRequest'])
	});
	return readSetupStatus(response, true);
}

export async function resetSetup() {
	return readSetupStatus(await setupRequest('/reset', { method: 'POST' }), true);
}
