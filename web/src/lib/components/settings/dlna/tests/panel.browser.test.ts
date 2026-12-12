import { expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { blankProfileForm, formToCreateRequest } from '../profiles/dlnaProfileForms';
import DLNASettingsPanel from '../DLNASettingsPanel.svelte';

const profile = { ...formToCreateRequest(blankProfileForm()), id: 'tv', name: 'Living room' };
const device = {
	ip: '192.0.2.6',
	profileId: 'tv',
	userAgent: 'Test TV',
	headersSummary: ['User-Agent: Test TV']
};
const save = vi.fn(async (settings) => settings);
const override = vi.fn();
const restart = vi.fn();
const edit = vi.fn(async ({ request }) => ({ ...profile, ...request }));
const idle = { isPending: false };
const refetch = vi.fn(async () => ({ data: undefined }));

vi.mock('../dlnaResources.svelte', () => ({
	createDLNAResources: () => ({
		settings: { refetch },
		profiles: { data: [profile], refetch },
		devices: { data: [device], refetch },
		overrides: { data: [], refetch },
		updateSettings: { mutateAsync: save },
		restart: { mutateAsync: restart },
		upsertOverride: { mutateAsync: override },
		updateProfile: { mutateAsync: edit },
		createProfile: idle,
		deleteProfile: idle,
		deleteOverride: idle,
		cloneProfile: idle,
		importProfile: idle,
		resetProfile: idle,
		restoreProfiles: idle
	})
}));
vi.mock('$lib/features/library/api', () => ({
	listMediaItems: async () => ({ items: [{ id: 'm1', filePaths: ['/media/Luna.mp4'] }] })
}));
vi.mock('$lib/settings/domains/searchMetadata', () => ({
	autocompleteMedia: async () => [{ results: [{ id: 'm1', title: 'Luna' }] }]
}));
vi.mock('$lib/features/library/filesApi', () => ({
	getMediaItemFilePreviewInfo: async () => undefined
}));
vi.mock('$lib/settings/dlnaProfilesApi', () => ({
	exportDLNARendererProfile: vi.fn(),
	traceDLNADeliveryDecision: async () => ({ capabilityTrace: [], reasonCodes: [], mode: 'direct' }),
	traceDLNAProfileMatch: async () => ({
		profileId: 'tv',
		profileName: profile.name,
		matchSource: 'match',
		headersSummary: device.headersSummary,
		candidates: [
			{
				profileId: 'tv',
				profileName: profile.name,
				selected: true,
				qualified: true,
				priority: 3,
				score: 80,
				minimumScore: 50,
				ruleTrace: [
					{ field: 'userAgent', value: device.userAgent, rule: 'Contains TV', result: 'pass' }
				]
			}
		]
	})
}));

const button = (name: string) => page.getByRole('button', { name, exact: true });
const field = (name: string) => page.getByRole('textbox', { name, exact: true });
const dialog = page.getByRole('dialog');

it('saves normalized network entries and rolls back a failed toggle with an alert', async () => {
	mountAction(DLNASettingsPanel, {});
	await button('Refresh').click();
	await field('Allowed CIDRs').fill(' 192.0.2.0/24 \n\n ::1/128');
	await button('Save settings').click();
	await expect.element(page.getByText('DLNA settings saved')).toBeVisible();
	expect(save).toHaveBeenCalledWith(
		expect.objectContaining({ allowedCidrs: ['192.0.2.0/24', '::1/128'] })
	);
	save.mockRejectedValueOnce(new Error('Cannot enable'));
	const toggle = page.getByRole('switch', { name: 'Enable DLNA' });
	await toggle.click();
	await expect.element(page.getByRole('alert')).toHaveTextContent('Cannot enable');
	await expect.element(toggle).not.toBeChecked();
});

it('requires confirmation to restart the server', async () => {
	mountAction(DLNASettingsPanel, {});
	await button('Restart DLNA').click();
	expect(restart).not.toHaveBeenCalled();
	await button('Restart').click();
	await expect.element(page.getByText('DLNA restarted')).toBeVisible();
	expect(restart).toHaveBeenCalledOnce();
});

it('offers device-specific actions and saves a manual override', async () => {
	mountAction(DLNASettingsPanel, {});
	await expect
		.element(page.getByRole('button', { name: /Override profile for 192/ }))
		.toBeVisible();
	await button('Add manual override').click();
	await field('IP').fill('192.0.2.9');
	await field('Delivery policy overrides').fill('{"mode":"direct"}');
	await button('Save override').click();
	await expect.element(dialog).not.toBeInTheDocument();
	expect(override).toHaveBeenCalledWith(
		expect.objectContaining({
			profileId: 'tv',
			ipAddress: '192.0.2.9',
			deliveryPolicyOverrides: { mode: 'direct' }
		})
	);
});

it('exposes keyboard help and preserves profile changes on submit', async () => {
	mountAction(DLNASettingsPanel, {});
	await button('Edit Living room').click();
	await field('Name').fill('Cinema');
	button('Matching JSON help').element().focus();
	await expect.element(page.getByRole('tooltip')).toHaveTextContent('JSON object');
	await userEvent.keyboard('{Escape}');
	await button('Save profile').click();
	await expect.element(dialog).not.toBeInTheDocument();
	expect(edit).toHaveBeenCalledWith(
		expect.objectContaining({ id: 'tv', request: expect.objectContaining({ name: 'Cinema' }) })
	);
});

it('enables decision tracing only for a selected file and returns focus on clear', async () => {
	mountAction(DLNASettingsPanel, {});
	await button('Open decision trace').click();
	const run = button('Run trace');
	await expect.element(run).toBeDisabled();
	const search = field('Search media files');
	await search.fill('Lu');
	await page.getByRole('button', { name: /Luna/ }).click();
	await run.click();
	await expect.element(page.getByText('Selected automatically')).toBeVisible();
	await button('Change selected media file').click();
	await expect.element(search).toHaveFocus();
	await expect.element(run).toBeDisabled();
	await userEvent.keyboard('{Escape}');
	await expect.element(dialog).not.toBeInTheDocument();
});
