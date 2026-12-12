import { expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import QualitySizeSettings from './QualitySizeSettings.svelte';

const { load, save } = vi.hoisted(() => ({ load: vi.fn(), save: vi.fn() }));
vi.mock('./resources.svelte', () => ({
	createQualitySizeResources: () => ({
		query: {
			data: [
				{
					name: 'CAM',
					qualityId: 'cam',
					minimumSizeMbPerMinute: 0,
					preferredSizeMbPerMinute: 8,
					maximumSizeMbPerMinute: 25
				}
			],
			refetch: load,
			isFetching: false
		},
		update: { mutateAsync: save, isPending: false }
	})
}));
const button = (name: string) => page.getByRole('button', { name, exact: true });
const field = (name: string) =>
	page.getByRole('spinbutton', { name: 'CAM ' + name + ' size GiB per hour' });

it('limits the preferred handle to its neighbors and reports its units', async () => {
	mountAction(QualitySizeSettings, {});
	const slider = page.getByRole('slider', { name: 'CAM size limits preferred' });
	await expect.element(slider).toHaveAttribute('aria-valuetext', '0.47 GiB per hour');
	slider.element().focus();
	await userEvent.keyboard('{Home}{ArrowLeft}');
	await expect.element(slider).toHaveAttribute('aria-valuenow', '0');
	await userEvent.keyboard('{PageUp}{ArrowRight}');
	await expect.element(field('preferred')).toHaveValue(1.1);
	await userEvent.keyboard('{End}{ArrowRight}');
	await expect.element(slider).toHaveAttribute('aria-valuenow', '1.46');
});

it('saves the precise edit, preserves adjacent server values and retries after a failure', async () => {
	mountAction(QualitySizeSettings, {});
	save
		.mockRejectedValueOnce(new Error('Save failed'))
		.mockImplementationOnce(async (qualities) => ({
			qualities: qualities.map((q: object) => ({ ...q, name: 'CAM' }))
		}));
	await field('minimum').fill('0.12');
	await button('Save sizes').click();
	await expect
		.element(page.getByRole('region', { name: 'Notifications' }))
		.toHaveTextContent('Save failed');
	await expect.element(field('minimum')).toHaveValue(0.12);
	await button('Save sizes').click();
	expect(save).toHaveBeenLastCalledWith([
		{
			qualityId: 'cam',
			minimumSizeMbPerMinute: 2.05,
			preferredSizeMbPerMinute: 8,
			maximumSizeMbPerMinute: 25
		}
	]);
	await expect.element(page.getByText('Quality sizes saved')).toBeVisible();
	load.mockRejectedValueOnce(new Error('Reload failed'));
	await button('Reload').click();
	await expect
		.element(page.getByRole('region', { name: 'Notifications' }))
		.toHaveTextContent('Reload failed');
});
