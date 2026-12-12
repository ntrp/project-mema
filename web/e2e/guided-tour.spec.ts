import { expect, test, type Page } from '@playwright/test';
import { login, mockSetup } from './support/setup';

const endpoint = '**/api/profile/tour';
const tour = (page: Page) => page.getByRole('region', { name: 'Guided tour' });
const button = (page: Page, name: string) => tour(page).getByRole('button', { name, exact: true });

function tourServer(step = 1) {
	let progress = { step, status: 'active' };
	return async (page: Page, role: 'admin' | 'user' = 'admin') => {
		const setup = await mockSetup(page, false, role);
		setup.completed = true;
		const profile = {
			id: 'some-id',
			username: 'owner',
			displayName: '',
			pictureUrl: '',
			role,
			updatedAt: '2026-01-01T00:00:00Z'
		};
		await page.route('**/api/profile', (route) => {
			const request = route.request();
			if (request.method() === 'PUT') Object.assign(profile, request.postDataJSON());
			return route.fulfill({ json: profile });
		});
		await page.route(endpoint, (route) => {
			expect(setup.authenticated && setup.completed).toBe(true);
			const request = route.request();
			if (request.method() === 'PUT') progress = request.postDataJSON();
			return route.fulfill({ json: progress });
		});
		return setup;
	};
}

async function expectStep(page: Page, step: number, path: string) {
	await expect(page).toHaveURL(path);
	await expect(tour(page)).toContainText(`Step ${step} of 5`);
}

test('waits for login and completed setup before starting the tour', async ({ page }) => {
	const state = await tourServer()(page);
	state.authenticated = false;
	state.completed = false;
	await page.goto('/');
	await expect(page.getByRole('heading', { name: 'Admin login' })).toBeVisible();
	await expect(tour(page)).toHaveCount(0);
	await login(page);
	await expect(page.getByRole('list', { name: 'Setup steps' })).toBeVisible();
	await expect(tour(page)).toHaveCount(0);
	state.completed = true;
	await page.goto('/discover');
	await expectStep(page, 1, '/discover');
});

test('keyboard navigation visits all five stops, resumes after reload and finishes', async ({
	page
}) => {
	await tourServer()(page);
	await page.goto('/discover');
	await expectStep(page, 1, '/discover');
	const box = (await tour(page).boundingBox())!;
	const viewport = page.viewportSize()!;
	expect(box.x + box.width / 2).toBeLessThan(viewport.width / 2);
	expect(box.y + box.height).toBeGreaterThan(viewport.height * 0.9);
	await button(page, 'Skip').press('Tab');
	await expect(button(page, 'Next')).toBeFocused();
	await page.keyboard.press('Enter');
	await expectStep(page, 2, '/movies');
	await button(page, 'Back').press('Space');
	await expectStep(page, 1, '/discover');
	await button(page, 'Next').click();
	await tour(page).getByRole('link', { name: 'Series' }).click();
	await expectStep(page, 2, '/series');
	await page.reload();
	await expectStep(page, 2, '/series');
	await button(page, 'Next').click();
	await expectStep(page, 3, '/activity');
	await button(page, 'Next').click();
	await expectStep(page, 4, '/settings/general');
	await button(page, 'Next').click();
	await expectStep(page, 5, '/profile');
	await button(page, 'Finish').press('Enter');
	await expect(tour(page)).toHaveCount(0);
	await Promise.all([page.waitForResponse(endpoint), page.reload()]);
	await expect(page.getByRole('button', { name: 'Restart tour' })).toBeVisible();
	await expect(tour(page)).toHaveCount(0);
});

test('collapsing the sidebar keeps the tour visible and keyboard focus on Next', async ({
	page
}) => {
	await tourServer()(page);
	await page.goto('/discover');
	await expectStep(page, 1, '/discover');
	const toggle = page.getByRole('button', { name: 'Toggle navigation' });
	await toggle.click();
	await expect(toggle).toHaveAttribute('aria-expanded', 'false');
	await expect(tour(page)).toBeInViewport({ ratio: 1 });
	await button(page, 'Next').press('Enter');
	await expectStep(page, 2, '/movies');
	await expect(button(page, 'Next')).toBeEnabled();
	await expect(button(page, 'Next')).toBeFocused();
	await page.keyboard.press('Enter');
	await expectStep(page, 3, '/activity');
	await expect(button(page, 'Back')).toBeInViewport({ ratio: 1 });
});

test('skip survives logout and another browser session, and Profile can restart the tour', async ({
	page,
	browser,
	baseURL
}) => {
	const connect = tourServer(3);
	await connect(page);
	await page.goto('/activity');
	await expectStep(page, 3, '/activity');
	await button(page, 'Skip').press('Space');
	await expect(tour(page)).toHaveCount(0);
	await page.getByRole('button', { name: 'User menu' }).click();
	await page.getByRole('menuitem', { name: 'Logout' }).click();
	await expect(page.getByRole('heading', { name: 'Admin login' })).toBeVisible();

	const other = await browser.newPage({ baseURL });
	try {
		const state = await connect(other);
		state.authenticated = false;
		await other.goto('/profile');
		await Promise.all([other.waitForResponse(endpoint), login(other)]);
		const restart = other.getByRole('button', { name: 'Restart tour' });
		await expect(restart).toBeVisible();
		await expect(tour(other)).toHaveCount(0);
		await restart.press('Enter');
		await expectStep(other, 1, '/discover');
		await other.reload();
		await expectStep(other, 1, '/discover');
	} finally {
		await other.close();
	}
});

test('regular users can visit account settings without opening admin routes', async ({ page }) => {
	await tourServer(3)(page, 'user');
	await page.goto('/activity');
	await expectStep(page, 3, '/activity');
	await button(page, 'Next').click();
	await expectStep(page, 4, '/profile');
	await expect(tour(page)).toContainText(/administrator/i);
	await button(page, 'Next').click();
	await expectStep(page, 5, '/profile');
	await button(page, 'Finish').click();
	await expect(tour(page)).toHaveCount(0);
});

test('narrow screens keep the tour controls and primary page actions usable', async ({ page }) => {
	await page.setViewportSize({ width: 320, height: 568 });
	await tourServer()(page);
	await page.goto('/discover');
	await expectStep(page, 1, '/discover');
	await expect(button(page, 'Next')).toBeInViewport({ ratio: 1 });
	await page.getByRole('button', { name: 'User menu' }).click();
	await page.getByRole('menuitem', { name: 'Profile' }).click();
	await expectStep(page, 1, '/profile');
	await page.getByLabel('Name', { exact: true }).fill('Test name');
	await page.getByRole('button', { name: 'Save profile' }).click();
	const saved = page.getByRole('button', { name: 'Profile saved' });
	await expect(saved).toBeVisible();
	const notice = (await saved.boundingBox())!;
	expect(notice.y + notice.height).toBeLessThanOrEqual((await tour(page).boundingBox())!.y);
	await saved.click();
	await expect(button(page, 'Next')).toBeInViewport({ ratio: 1 });
	await expect(button(page, 'Skip')).toBeInViewport({ ratio: 1 });
	await button(page, 'Next').click();
	await expectStep(page, 2, '/movies');
	await expect(button(page, 'Back')).toBeInViewport({ ratio: 1 });
	await button(page, 'Skip').click();
	await expect(tour(page)).toHaveCount(0);
});
