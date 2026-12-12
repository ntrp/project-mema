import { mount, unmount, type Component } from 'svelte';
import { page } from 'vitest/browser';
import { expect, it, onTestFinished, vi } from 'vitest';
import RenderWithAppShell from '$lib/components/rendered/RenderWithAppShell.svelte';
import { createAppShell } from '$lib/components/rendered/appShellTestData';
import SetupWizard from './SetupWizard.svelte';
import '../../../styles.css';

const { goto } = vi.hoisted(() => ({ goto: vi.fn() }));
vi.mock('$app/navigation', () => ({ goto }));
vi.mock('$app/state', () => ({ page: { url: new URL('http://localhost/setup?step=library') } }));

function show(completed = false) {
	const resetSetup = vi.fn().mockResolvedValue({ completed: false, steps: [] });
	const advanceSetup = vi
		.fn()
		.mockResolvedValue({ completed: false, steps: [{ id: 'roots', ok: true }] });
	const app = $state(
		Object.assign(createAppShell(), {
			setupStatus: { bootstrapRequired: false, completed, steps: [] },
			setupBusy: false,
			resetSetup,
			advanceSetup,
			logout: vi.fn(),
			libraryFolders: [
				{ id: 'movies', path: '/media', kind: 'movie', manual: false, createdAt: '', updatedAt: '' }
			]
		})
	);
	const target = document.createElement('div');
	document.body.append(target);
	const view = mount(RenderWithAppShell, {
		target,
		props: { component: SetupWizard as Component<Record<string, unknown>>, app }
	});
	onTestFinished(async () => {
		await unmount(view);
		target.remove();
		vi.clearAllMocks();
	});
	return { app, resetSetup, advanceSetup };
}

it('allows an admin to cancel a restore before the first library folder is added', async () => {
	const { app, advanceSetup } = show();
	const folders = app.libraryFolders.splice(0);
	const restore = page.getByRole('button', { name: 'Restore backup' });
	app.setupBusy = true;
	await expect.element(restore).toBeDisabled();
	app.setupBusy = false;
	await restore.click();
	const dialog = page.getByRole('dialog', { name: 'Restore backup' });
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	await expect.element(dialog).not.toBeInTheDocument();
	await expect.element(restore).toBeEnabled();
	expect(advanceSetup).not.toHaveBeenCalled();
	app.libraryFolders.push(...folders);
	await expect.element(restore).not.toBeInTheDocument();
	await expect
		.element(page.getByRole('button', { name: 'Continue' }))
		.toHaveAttribute('aria-disabled', 'false');
});

it('advances from an accessible current step and moves focus to the next panel', async () => {
	const { advanceSetup } = show();
	await expect
		.element(page.getByRole('link', { name: 'Library' }))
		.toHaveAttribute('aria-current', 'step');
	await expect
		.element(page.getByRole('link', { name: 'Metadata' }))
		.toHaveAttribute('aria-disabled', 'true');
	await page.getByRole('button', { name: 'Continue' }).click();
	expect(advanceSetup).toHaveBeenCalledWith('roots', false);
	await vi.waitFor(() =>
		expect(goto).toHaveBeenCalledWith('/setup?step=metadata', { noScroll: true })
	);
	await expect.element(page.getByRole('heading', { name: 'Library', exact: true })).toHaveFocus();
});

it('confirms a setup reset only from the modal', async () => {
	const { resetSetup } = show(true);
	await expect.element(page.getByRole('status')).toHaveTextContent('Setup is complete');
	const reset = page.getByRole('button', { name: 'Reset setup' });
	await reset.click();
	const dialog = page.getByRole('dialog', { name: 'Reset setup?' });
	await dialog.getByRole('button', { name: 'Cancel' }).click();
	expect(resetSetup).not.toHaveBeenCalled();
	await reset.click();
	await dialog.getByRole('button', { name: 'Reset setup' }).click();
	await vi.waitFor(() => expect(resetSetup).toHaveBeenCalledOnce());
	await expect.element(dialog).not.toBeInTheDocument();
});
