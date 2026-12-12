import { createRawSnippet, mount, unmount } from 'svelte';
import { expect, it, vi, onTestFinished } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { basePrimaryItems, settingsPrimaryItem } from '../navigation/appNavigation';
import Layout from '../../../../routes/+layout.svelte';

const { mock, current, refetch, navigation } = vi.hoisted(() => ({
	mock: vi.fn(),
	navigation: { to: null as null | { url: URL } },
	current: { route: { id: '/movies' }, url: new URL('http://localhost/movies'), params: {} },
	refetch: vi.fn()
}));
vi.mock('$app/navigation', () => ({ goto: vi.fn(), afterNavigate: vi.fn() }));
vi.mock('$app/state', () => ({ page: current, navigating: navigation }));
vi.mock('./controller/index.svelte', () => ({ createAppShellController: mock }));
vi.mock('$lib/features/library/queries.svelte', () => ({
	createMediaItemsQuery: () => ({ data: [] })
}));
vi.mock('$lib/features/media/queries.svelte', () => ({
	createMetadataDetailQuery: () => ({}),
	createPersonDetailQuery: () => ({
		data: {
			appearances: [{ backdropPath: window.location.origin + '/src/lib/assets/favicon.svg' }]
		}
	})
}));
vi.mock('$lib/features/settings/resources/eventNotifications.svelte', () => ({
	createEventNotificationsResource: () => ({
		query: {
			refetch,
			data: {
				events: [
					{
						id: '1',
						severity: 'error',
						category: 'Library',
						message: 'Scan failed',
						createdAt: '2026-01-01T10:00:00Z'
					},
					{
						id: '2',
						severity: 'info',
						category: 'Library',
						message: 'Scan started',
						createdAt: '2026-01-01T09:00:00Z'
					}
				]
			}
		}
	})
}));

async function show(overrides: Record<string, unknown> = {}) {
	await page.viewport(1200, 850);
	const path = '/movies';
	current.route.id = path;
	current.url = new URL('http://localhost' + path);
	const app = {
		authenticated: true,
		isAdmin: true,
		setupStatus: { completed: true },
		route: {},
		primaryItems: [...basePrimaryItems, settingsPrimaryItem],
		activePrimarySection: 'library',
		activeSubmenuSection: 'movies',
		activeHomeSection: 'movies',
		activeView: 'home',
		searchQuery: '',
		autocompleteGroups: [],
		message: '',
		errorMessage: '',
		libraryFolders: [],
		connectEvents: vi.fn(),
		disconnectEvents: vi.fn(),
		initialise: vi.fn(),
		applyRoute: vi.fn(),
		...overrides
	};
	mock.mockReturnValue(app);
	const target = document.createElement('div');
	document.body.append(target);
	const children = createRawSnippet(() => ({
		render: () => '<div>Library content</div>'
	}));
	const layout = mount(Layout, { target, props: { children } });
	onTestFinished(async () => {
		await unmount(layout);
		target.remove();
	});
	return app;
}

it('shares one main area and opens the warning menu by keyboard', async () => {
	const app = await show();
	await expect.element(page.getByRole('main')).toHaveTextContent('Library content');
	expect(app.connectEvents).toHaveBeenCalledOnce();
	expect(page.getByRole('link', { name: 'Movies' }).element()).toHaveAttribute(
		'aria-current',
		'page'
	);
	const trigger = page.getByRole('button', { name: /Warning and error events, 1 error/ });
	trigger.element().focus();
	await userEvent.keyboard('{Enter}');
	await expect.element(page.getByRole('menuitem', { name: /Scan failed/ })).toBeVisible();
	expect(refetch).toHaveBeenCalled();
	await userEvent.keyboard('{ArrowDown}');
	await expect.element(page.getByRole('menuitem', { name: /Scan failed/ })).toHaveFocus();
	expect(page.getByText('Scan started').query()).toBeNull();
	await userEvent.keyboard('{Escape}');
	await expect.element(trigger).toHaveFocus();
});

it('provides a visible retry for setup failures', async () => {
	const app = await show({ setupStatus: undefined, setupError: 'Unable to start' });
	await expect.element(page.getByRole('alert')).toHaveTextContent('Unable to start');
	await page.getByRole('button', { name: 'Retry' }).click();
	expect(app.initialise).toHaveBeenCalledTimes(2);
});

it('shows only sign-in fields until authenticated', async () => {
	await show({
		authenticated: false,
		username: '',
		password: '',
		errorMessage: 'Sign in again',
		login: vi.fn()
	});
	await expect.element(page.getByRole('alert')).toHaveTextContent('Sign in again');
	await expect.element(page.getByRole('button', { name: 'Log in' })).toBeVisible();
	expect(page.getByRole('navigation').query()).toBeNull();
});

it('explains incomplete setup and keeps admin actions hidden for non-admins', async () => {
	await show({ setupStatus: { completed: false }, isAdmin: false, setupError: 'Try later' });
	await expect.element(page.getByRole('heading', { name: 'Setup is incomplete' })).toBeVisible();
	await expect.element(page.getByRole('button', { name: 'Check setup status' })).toBeVisible();
	expect(page.getByRole('navigation').query()).toBeNull();
});

it('keeps decorative backdrops out of the accessible name of the page', async () => {
	await show({ activeView: 'person-detail' });
	const image = document.querySelector('#main-content > div > img');
	expect(image?.getAttribute('alt')).toBe('');
	expect(image?.getAttribute('src')).toContain('/src/lib/assets/favicon.svg');
	await expect.element(page.getByRole('main')).toHaveTextContent('Library content');
});

it('announces an incoming view and keeps the current content available', async () => {
	navigation.to = { url: new URL('http://localhost/settings/quality') };
	onTestFinished(() => {
		navigation.to = null;
	});
	await show();
	await expect
		.element(page.getByRole('status').filter({ hasText: 'Loading view' }))
		.toBeInTheDocument();
	expect(document.querySelector('#main-content')).toHaveAttribute('aria-busy', 'true');
	await expect.element(page.getByRole('main')).toHaveTextContent('Library content');
});

it('lets the sidebar action navigate once and leaves modified clicks alone', async () => {
	const selectSubmenuSection = vi.fn();
	await show({ selectSubmenuSection });
	const link = page.getByRole('link', { name: 'Series', exact: true }).element();
	const click = new MouseEvent('click', { bubbles: true, cancelable: true });
	link.dispatchEvent(click);
	expect(click.defaultPrevented).toBe(true);
	expect(selectSubmenuSection).toHaveBeenCalledExactlyOnceWith('series');
	const modified = new MouseEvent('click', { bubbles: true, cancelable: true, ctrlKey: true });
	document.addEventListener('click', (event) => event.preventDefault(), { once: true });
	link.dispatchEvent(modified);
	expect(selectSubmenuSection).toHaveBeenCalledOnce();
});
