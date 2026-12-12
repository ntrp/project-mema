import { mount, tick, unmount } from 'svelte';
import { afterEach, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';
import BackupSettings from './BackupSettings.svelte';
import type { BackupJob, BackupPreview } from './api';

const phrase = globalThis.crypto.randomUUID();
const { Response } = globalThis;
const job: BackupJob = {
	id: 'abc',
	status: 'ready',
	message: '',
	createdAt: '2026-03-20T13:03:00Z'
};
const preview: BackupPreview = {
	digest: 'preview-digest',
	version: 1,
	createdAt: job.createdAt,
	users: 2,
	profiles: 3,
	mediaItems: 247,
	libraryFolders: 5,
	providers: 4,
	setupComplete: true,
	canRestore: true
};
const target = document.createElement('div');
let mounted: ReturnType<typeof mount>;

function button(name: string) {
	const node = [...document.querySelectorAll('button')].find(
		(item) => item.textContent?.trim() === name
	);
	if (!node) throw new Error(`Missing button ${name}`);
	return node;
}

async function setup(latest: object = {}) {
	const fetch = vi.fn<typeof globalThis.fetch>().mockResolvedValueOnce(Response.json(latest));
	vi.stubGlobal('fetch', fetch);
	document.body.append(target);
	mounted = mount(BackupSettings, { target });
	await vi.waitFor(() => expect(button('Create backup').disabled).toBe(false));
	return fetch;
}

afterEach(async () => {
	await unmount(mounted);
	target.remove();
	vi.unstubAllGlobals();
	vi.restoreAllMocks();
});

async function fill(field: string, value: string) {
	const input = document.querySelector<globalThis.HTMLInputElement>(field)!;
	input.value = value;
	input.dispatchEvent(new Event('input', { bubbles: true }));
	await tick();
}

async function chooseFile() {
	const file = document.querySelector<globalThis.HTMLInputElement>('input[type=file]')!;
	const transfer = new globalThis.DataTransfer();
	transfer.items.add(new globalThis.File(['fixture'], 'library.mema'));
	file.files = transfer.files;
	file.dispatchEvent(new Event('change', { bubbles: true }));
	await fill('[role=dialog] input[type=password]', phrase);
	await userEvent.click(button('Preview backup'));
}

it('checks matching passphrases, polls the job and downloads an encrypted file', async () => {
	const fetch = await setup();
	fetch
		.mockResolvedValueOnce(Response.json({ ...job, status: 'running' }))
		.mockResolvedValueOnce(Response.json(job))
		.mockResolvedValueOnce(new Response('encrypted'));
	const download = vi
		.spyOn(globalThis.HTMLAnchorElement.prototype, 'click')
		.mockImplementation(() => {});
	const inputs = target.querySelectorAll('input');
	await fill('input[placeholder]', phrase);
	await fill('label:nth-child(2) input', phrase + 'x');
	await userEvent.click(button('Create backup'));
	expect(target.textContent).toContain('do not match');
	expect(fetch).toHaveBeenCalledOnce();
	await fill('label:nth-child(2) input', phrase);
	await userEvent.click(button('Create backup'));
	expect(button('Create backup').disabled).toBe(true);
	expect(target.querySelectorAll('[role=status]')).toHaveLength(1);
	expect([...inputs].every((field) => !field.value)).toBe(true);
	await vi.waitFor(() => expect(target.textContent).toContain('Backup ready'), { timeout: 4000 });
	await userEvent.click(button('Download backup'));
	await vi.waitFor(() => expect(download).toHaveBeenCalledOnce());
	expect(fetch.mock.calls.map(([url]) => url)).toEqual([
		'/api/system/backups',
		'/api/system/backups',
		'/api/system/backups/abc',
		'/api/system/backups/abc/download'
	]);
});

it('recovers the latest job after an expired download', async () => {
	const fetch = await setup({ job });
	fetch
		.mockResolvedValueOnce(Response.json({ message: 'Expired' }, { status: 404 }))
		.mockResolvedValueOnce(
			Response.json({ job: { ...job, status: 'failed', message: 'Retry backup' } })
		);
	await userEvent.click(button('Download backup'));
	await vi.waitFor(() => expect(target.textContent).toContain('Expired'));
	await userEvent.click(button('Check status'));
	await vi.waitFor(() => expect(target.textContent).toContain('Retry backup'));
	expect(button('Create backup').disabled).toBe(false);
});

it('rejects invalid files and only previews on a populated installation', async () => {
	const fetch = await setup();
	const pending = Promise.withResolvers<globalThis.Response>();
	fetch
		.mockReturnValueOnce(pending.promise)
		.mockResolvedValueOnce(Response.json({ ...preview, canRestore: false }));
	await userEvent.click(button('Restore backup'));
	await chooseFile();
	expect(document.querySelectorAll('[role=dialog] [role=status]')).toHaveLength(1);
	pending.resolve(Response.json({ message: 'Invalid backup' }, { status: 400 }));
	await vi.waitFor(() => expect(document.body.textContent).toContain('Invalid backup'));
	await userEvent.click(button('Preview backup'));
	await vi.waitFor(() => expect(document.body.textContent).toContain('already has data'));
	expect(document.body.textContent).not.toContain('Restore now');
	await userEvent.click(button('Choose another file'));
	await tick();
	expect(
		document.querySelector<globalThis.HTMLInputElement>('[role=dialog] input[type=password]')?.value
	).toBe('');
	await userEvent.click(button('Cancel'));
	await vi.waitFor(() => expect(document.querySelector('[role=dialog]')).toBeNull());
	expect(fetch).toHaveBeenCalledTimes(3);
});

it('requires explicit modal confirmation, supports retry and asks for a fresh login', async () => {
	const fetch = await setup();
	fetch
		.mockResolvedValueOnce(Response.json(preview))
		.mockResolvedValueOnce(Response.json({ message: 'Restore failed' }, { status: 409 }))
		.mockResolvedValueOnce(new Response(null, { status: 204 }));
	await userEvent.click(button('Restore backup'));
	await chooseFile();
	await vi.waitFor(() => expect(document.body.textContent).toContain('247'));
	expect(document.body.textContent).toContain('Integrations may resume immediately');
	expect(button('Restore now').disabled).toBe(true);
	await fill('[role=dialog] input', 'RESTORE');
	await userEvent.click(button('Restore now'));
	await vi.waitFor(() => expect(document.body.textContent).toContain('Restore failed'));
	expect(button('Restore now').disabled).toBe(true);
	await fill('[role=dialog] input', 'RESTORE');
	await userEvent.click(button('Restore now'));
	await vi.waitFor(() => expect(document.body.textContent).toContain('Backup restored'));
	expect(document.body.textContent).toContain('Restart Mema');
	expect(document.querySelector('[role=dialog] a')?.getAttribute('href')).toBe('/');
	const body = fetch.mock.calls[3][1]?.body as globalThis.FormData;
	expect(body.get('digest')).toBe(preview.digest);
	expect(body.get('confirm')).toBe('RESTORE');
	expect(body.get('passphrase')).toBe(phrase);
});
