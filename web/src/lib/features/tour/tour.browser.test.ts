import { mount, tick, unmount, type Component } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import type { AppShellController } from '$lib/features/app/appShellContext';
import { createAppShell } from '$lib/components/rendered/appShellTestData';
import { userSummary } from '$lib/components/rendered/appShellTestValues';
import RenderWithAppShell from '$lib/components/rendered/RenderWithAppShell.svelte';
import type { TourState } from './steps';
import TourHarness from './TourHarness.svelte';

const { client, navigate } = vi.hoisted(() => ({
	client: { GET: vi.fn(), PUT: vi.fn() },
	navigate: vi.fn()
}));
vi.mock('$lib/api/client', () => ({ client }));
vi.mock('$app/navigation', () => ({ goto: navigate }));
vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));

describe('guided tour in the signed-in shell', () => {
	let view: object;
	let app: AppShellController;
	const region = page.getByRole('region', { name: 'Guided tour' });
	const button = (name: string) => page.getByRole('button', { name, exact: true });

	beforeEach(async () => {
		vi.resetAllMocks();
		client.GET.mockResolvedValue({ data: { step: 1, status: 'active' } });
		client.PUT.mockImplementation(async (_path: string, { body }: { body: TourState }) => ({
			data: body
		}));
		view = mount(RenderWithAppShell, {
			target: document.body,
			props: {
				app: createAppShell(),
				component: TourHarness as Component<Record<string, unknown>>,
				componentProps: {
					ready: (shell: AppShellController) => {
						app = shell;
					}
				}
			}
		});
		await tick();
	});

	afterEach(async () => {
		await unmount(view);
		vi.restoreAllMocks();
	});

	function signIn() {
		app.currentUser = userSummary();
		app.setupStatus = { bootstrapRequired: false, completed: true, steps: [] };
		app.authenticated = true;
	}

	it('reserves and releases space for page controls while the tour is docked', async () => {
		signIn();
		await expect.element(region).toBeVisible();
		const root = document.documentElement;
		const height = () => parseInt(root.style.getPropertyValue('--tour-clearance'));
		if (!height()) await button('Toggle sidebar').click();
		await vi.waitFor(() => expect(height()).toBeGreaterThan(0));
		app.message = 'Profile saved';
		await button('Profile saved').click();
		expect(app.message).toBe('');
		app.errorMessage = 'Try later';
		await button('Try later').click();
		expect(app.errorMessage).toBe('');
		const scroll = vi.spyOn(window, 'scrollTo').mockImplementation(() => {});
		vi.spyOn(window, 'scrollY', 'get').mockReturnValue(800);
		window.dispatchEvent(new Event('scroll'));
		await button('Scroll to top').click();
		expect(scroll).toHaveBeenCalledWith({ top: 0, behavior: 'smooth' });
		await button('Skip').click();
		await vi.waitFor(() => expect(root.style.getPropertyValue('--tour-clearance')).toBe(''));
	});

	it('allows restart after a failed read without exposing a previously dismissed step', async () => {
		client.GET.mockResolvedValue({ error: { message: 'unavailable' } });
		signIn();
		await expect.element(page.getByRole('alert')).toHaveTextContent('Could not load');
		expect(region.query()).toBeNull();
		await button('Restart tour').click();
		await expect.element(region).toHaveTextContent('Step 1 of 5');
	});

	it('waits for a user and completed setup, then resumes without forcing navigation', async () => {
		app.authenticated = true;
		app.currentUser = userSummary();
		app.setupStatus = { bootstrapRequired: false, completed: false, steps: [] };
		await tick();
		expect(client.GET).not.toHaveBeenCalled();
		expect(region.query()).toBeNull();
		client.GET.mockResolvedValue({ data: { step: 2, status: 'active' } });
		signIn();
		await expect.element(region).toHaveTextContent('Step 2 of 5');
		await expect
			.element(region.getByRole('link', { name: 'Series' }))
			.toHaveAttribute('href', '/series');
		expect(navigate).not.toHaveBeenCalled();
		await button('Back').click();
		await expect.element(button('Back')).toBeDisabled();
		expect(navigate).toHaveBeenCalledWith('/discover', { keepFocus: true });
		await button('Skip').click();
		await expect.element(region).not.toBeInTheDocument();
		expect(client.PUT).toHaveBeenLastCalledWith(
			'/profile/tour',
			expect.objectContaining({
				body: { step: 1, status: 'skipped' }
			})
		);
	});

	it.each(['skipped', 'completed'])(
		'restarts a %s tour and supports finishing from Profile',
		async (status) => {
			client.GET.mockResolvedValue({ data: { step: 5, status } });
			signIn();
			await vi.waitFor(() => expect(app.tour.state?.status).toBe(status));
			expect(region.query()).toBeNull();
			await button('Restart tour').click();
			await expect.element(region).toHaveTextContent('Step 1 of 5');
			for (const destination of ['/movies', '/activity', '/settings/general', '/profile']) {
				await button('Next').click();
				await vi.waitFor(() =>
					expect(navigate).toHaveBeenLastCalledWith(destination, { keepFocus: true })
				);
			}
			await button('Finish').click();
			await expect.element(region).not.toBeInTheDocument();
			expect(app.tour.state).toEqual({ step: 5, status: 'completed' });
		}
	);

	it('leaves the step open after a failed save and allows retry', async () => {
		signIn();
		client.PUT.mockResolvedValueOnce({ error: { message: 'unavailable' } });
		await button('Next').click();
		await expect.element(region.getByRole('alert')).toHaveTextContent('Try again');
		expect(navigate).not.toHaveBeenCalled();
		await button('Next').click();
		await expect.element(region).toHaveTextContent('Step 2 of 5');
		expect(region.getByRole('alert').query()).toBeNull();
	});

	it('cancels outstanding progress changes and clears the tour on account switch', async () => {
		const pending = Promise.withResolvers<{ data: TourState }>();
		client.PUT.mockReturnValueOnce(pending.promise);
		signIn();
		await button('Next').click();
		const { signal } = client.PUT.mock.calls[0][1] as { signal: AbortSignal };
		await app.tour.update(3);
		expect(client.PUT).toHaveBeenCalledTimes(1);
		app.authenticated = false;
		app.currentUser = undefined;
		await tick();
		expect(region.query()).toBeNull();
		client.GET.mockResolvedValue({ data: { step: 4, status: 'active' } });
		app.currentUser = { ...userSummary(), id: 'another', role: 'user' };
		app.authenticated = true;
		await expect.element(region).toHaveTextContent('administrator');
		pending.resolve({ data: { step: 2, status: 'active' } });
		await vi.waitFor(() => expect(app.tour.busy).toBe(false));
		expect(signal.aborted).toBe(true);
		expect(navigate).not.toHaveBeenCalled();
		await expect
			.element(region.getByRole('link', { name: 'Settings' }))
			.toHaveAttribute('href', '/profile');
	});
});
