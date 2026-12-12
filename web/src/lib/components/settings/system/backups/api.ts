import type { components } from '$lib/api/generated/schema';

export type BackupJob = components['schemas']['BackupJob'];
export type BackupPreview = components['schemas']['BackupPreview'];

export function passphraseError(value: string) {
	if (Array.from(value).length < 12) return 'Use at least 12 characters.';
	if (new globalThis.TextEncoder().encode(value).length > 256)
		return 'The passphrase must fit within 256 bytes.';
	return '';
}

export function failureMessage(cause: unknown) {
	return cause instanceof Error ? cause.message : 'Backup request failed. Please try again.';
}

async function request(path: string, init?: Parameters<typeof globalThis.fetch>[1]) {
	const response = await globalThis.fetch(`/api/system/backups${path}`, {
		credentials: 'include',
		cache: 'no-store',
		redirect: 'error',
		...init
	});
	if (!response.ok) {
		const error = await response.json().catch(() => undefined);
		throw new Error(
			error?.message || `Backup request failed (${response.status}). Please try again.`
		);
	}
	return response;
}

export async function latestJob(signal: AbortSignal) {
	const response = await request('', { signal });
	const data: components['schemas']['BackupJobResponse'] = await response.json();
	return data.job;
}

export async function getJob(id: string, signal: AbortSignal): Promise<BackupJob> {
	return (await request(`/${encodeURIComponent(id)}`, { signal })).json();
}

export async function createBackup(passphrase: string): Promise<BackupJob> {
	const response = await request('', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify({ passphrase })
	});
	return response.json();
}

export async function downloadBackup(job: BackupJob) {
	const response = await request(`/${encodeURIComponent(job.id)}/download`);
	const url = URL.createObjectURL(await response.blob());
	const anchor = document.createElement('a');
	anchor.download = `mema-${job.createdAt.replace(/[:.]/g, '-')}.mema`;
	anchor.href = url;
	anchor.click();
	window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function upload(file: globalThis.File, passphrase: string) {
	if (!file.size || file.size > 128 * 1024 * 1024) {
		throw new Error('Choose a non-empty backup file up to 128 MiB.');
	}
	const body = new globalThis.FormData();
	body.set('file', file);
	body.set('passphrase', passphrase);
	return body;
}

export async function previewBackup(
	file: globalThis.File,
	passphrase: string
): Promise<BackupPreview> {
	const response = await request('/preview', { method: 'POST', body: upload(file, passphrase) });
	return response.json();
}

export async function restoreBackup(
	file: globalThis.File,
	passphrase: string,
	digest: string,
	confirm: string
) {
	const body = upload(file, passphrase);
	body.set('digest', digest);
	body.set('confirm', confirm);
	const response = await request('/restore', { method: 'POST', body });
	if (response.status !== 204)
		throw new Error('Could not confirm the restore. Check the installation.');
}
