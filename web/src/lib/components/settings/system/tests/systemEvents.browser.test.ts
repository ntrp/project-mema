import { expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { time, button, activate, systemProps, mountSystem } from './systemHarness';

const calls = vi.hoisted(() => ({ clear: vi.fn(), remove: vi.fn(), loadMore: vi.fn() }));
vi.mock('../events/systemEventSubscription', () => ({
	subscribeSystemEvents: ({ onOpen }: { onOpen: () => void }) => {
		onOpen();
		return vi.fn();
	}
}));
vi.mock('$lib/features/settings/resources/systemEvents.svelte', () => ({
	createSystemEventsResource: () => ({
		query: {
			data: {
				events: ['info', 'warning', 'error'].map((severity) => ({
					id: severity,
					category: 'System',
					severity,
					createdAt: time,
					message: 'Test ' + severity,
					data: severity === 'error' ? { error: 'Out of space' } : undefined
				})),
				hasMore: true
			}
		},
		clear: { mutateAsync: calls.clear },
		remove: { mutateAsync: calls.remove },
		loadMore: calls.loadMore
	})
}));

it('filters by severity from the keyboard and confirms individual event deletion', async () => {
	calls.remove.mockRejectedValueOnce(new Error('Delete failed'));
	mountSystem(systemProps('events'));
	for (const name of ['Info', 'Warning', 'Error'])
		await expect.element(page.getByRole('img', { name })).toBeVisible();
	await activate('Event severity, Info');
	await userEvent.keyboard('{End}{Enter}');
	await expect.element(page.getByText('Test info')).not.toBeInTheDocument();
	await expect.element(page.getByText('Out of space')).toBeVisible();
	await button('Delete event Test error').click();
	expect(calls.remove).not.toHaveBeenCalled();
	await button('Delete event').click();
	expect(calls.remove).toHaveBeenCalledWith('error');
	await expect.element(page.getByRole('alert')).toHaveTextContent('Delete failed');
});
it('loads more events, supports cancelling and announces successful clearing', async () => {
	const view = mountSystem(systemProps('events'));
	view.querySelector('table')?.parentElement?.parentElement?.dispatchEvent(new Event('scroll'));
	await button('Clear all events').click();
	await button('Cancel').click();
	expect(calls.clear).not.toHaveBeenCalled();
	await button('Clear all events').click();
	await button('Clear all').click();
	expect(calls.clear).toHaveBeenCalledOnce();
	await expect.element(page.getByText('Events cleared')).toBeVisible();
	expect(calls.loadMore).toHaveBeenCalledWith(time);
});
