import { it, expect, vi } from 'vitest';
import { page } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import DLNASystemPanel from './DLNASystemPanel.svelte';

const refetch = vi.hoisted(() => vi.fn());
vi.mock('$lib/components/settings/dlna/dlnaStatus.svelte', () => ({
	createDLNAStatusQuery: () => ({
		data: { status: { running: true } },
		isPending: false,
		isFetching: false,
		error: new Error('Refresh failed'),
		refetch
	})
}));

it('retains the last DLNA status alongside an announced refresh error', async () => {
	const target = mountAction(DLNASystemPanel, {});
	await expect.element(page.getByRole('alert')).toHaveTextContent('Refresh failed');
	expect(target.querySelector('dl dd')?.textContent).toBe('Running');
	await page.getByRole('button', { name: 'Refresh' }).click();
	expect(refetch).toHaveBeenCalledOnce();
});
