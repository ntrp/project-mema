import { afterEach, expect, it, vi } from 'vitest';
import {
	createBackup,
	downloadBackup,
	getJob,
	latestJob,
	passphraseError,
	previewBackup,
	restoreBackup,
	type BackupJob
} from './api';

const phrase = globalThis.crypto.randomUUID();
const root = '/api/system/backups';
const job: BackupJob = {
	id: 'one',
	createdAt: '2026-02-01T14:00:00Z',
	message: '',
	status: 'ready'
};
const file = new globalThis.File(['fixture'], 'backup.mema');
const signal = new AbortController().signal;
const request = vi.fn<typeof globalThis.fetch>();

afterEach(() => {
	vi.unstubAllGlobals();
	vi.resetAllMocks();
});

it('validates passphrase limits by Unicode character count and UTF-8 bytes', () => {
	expect(passphraseError('🔑'.repeat(11))).toContain('12');
	expect(passphraseError('🔑'.repeat(12))).toBe('');
	expect(passphraseError('É'.repeat(128))).toBe('');
	expect(passphraseError('É'.repeat(129))).toContain('256');
});

it('tracks the latest and current job with authenticated uncached requests', async () => {
	vi.stubGlobal('fetch', request);
	request
		.mockResolvedValueOnce(globalThis.Response.json({ job }))
		.mockResolvedValueOnce(globalThis.Response.json(job))
		.mockResolvedValueOnce(globalThis.Response.json(job));
	expect(await latestJob(signal)).toEqual(job);
	expect(await createBackup(phrase)).toEqual(job);
	expect(await getJob(job.id, signal)).toEqual(job);
	expect(request.mock.calls.map(([url]) => url)).toEqual([root, root, root + '/one']);
	for (const [, init] of request.mock.calls) {
		expect(init).toMatchObject({ credentials: 'include', cache: 'no-store', redirect: 'error' });
	}
	expect(request.mock.calls[1][1]?.body).toEqual(JSON.stringify({ passphrase: phrase }));
});

it('submits the previewed file again with its digest, never secrets in the URL', async () => {
	vi.stubGlobal('fetch', request);
	request
		.mockResolvedValueOnce(globalThis.Response.json({ digest: 'digest-one' }))
		.mockResolvedValueOnce(new globalThis.Response(null, { status: 204 }));
	const preview = await previewBackup(file, phrase);
	await restoreBackup(file, phrase, preview.digest, 'RESTORE');
	expect(request.mock.calls.map(([url]) => url)).toEqual([root + '/preview', root + '/restore']);
	for (const [, init] of request.mock.calls) {
		const body = init?.body as globalThis.FormData;
		expect(body.get('file')).toBe(file);
		expect(body.get('passphrase')).toBe(phrase);
	}
	const data = request.mock.calls[1][1]?.body as globalThis.FormData;
	expect(data.get('digest')).toBe(preview.digest);
	expect(data.get('confirm')).toBe('RESTORE');
});

it('rejects empty or oversized uploads before accessing the network', async () => {
	vi.stubGlobal('fetch', request);
	for (const size of [0, 128 * 1024 * 1024 + 1]) {
		await expect(previewBackup({ size } as globalThis.File, phrase)).rejects.toThrow('128 MiB');
	}
	expect(request).not.toHaveBeenCalled();
});

it('shows actionable errors and rejects unexpected restore responses', async () => {
	vi.stubGlobal('fetch', request);
	request
		.mockResolvedValueOnce(
			globalThis.Response.json({ message: 'Session expired' }, { status: 401 })
		)
		.mockResolvedValueOnce(new globalThis.Response('html', { status: 502 }))
		.mockResolvedValueOnce(globalThis.Response.json({}));
	await expect(downloadBackup(job)).rejects.toThrow('Session expired');
	await expect(latestJob(signal)).rejects.toThrow('502');
	await expect(restoreBackup(file, phrase, 'digest', 'RESTORE')).rejects.toThrow('confirm');
});
