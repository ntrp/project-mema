import { expect, test } from '@playwright/test';
import { login, mockSetup } from './support/setup';

test('starts at Library after bootstrap and reloads wizard queries', async ({ page }) => {
	const state = await mockSetup(page, true);
	const authRequests: string[] = [];
	page.on('request', (request) => {
		const { pathname } = new URL(request.url());
		if (pathname.startsWith('/api/auth/')) authRequests.push(pathname);
	});
	await page.goto('/');
	await expect(page).toHaveURL(/\/setup$/);
	await expect(page.getByRole('heading', { name: 'Admin user' })).toBeVisible();
	await expect(page.getByLabel('Username')).toBeEmpty();
	await expect(page.getByLabel('Password')).toBeEmpty();
	await expect(page.getByRole('button', { name: 'Log in' })).toHaveCount(0);
	const folders = page.waitForRequest('**/api/settings/library/folders');
	await login(page, 'Create admin');
	await folders;
	await expect(page).toHaveURL(/\/setup\?step=library$/);
	const rail = page.getByRole('list', { name: 'Setup steps' });
	await expect(rail.locator('[aria-current="step"]')).toHaveAccessibleName('Library');
	await expect(rail.getByRole('link', { name: 'Database' })).toHaveCount(0);
	await expect(page.getByRole('heading', { name: 'Admin login' })).toHaveCount(0);
	expect(state.submissions).toEqual([]);
	const reloadedFolders = page.waitForRequest('**/api/settings/library/folders');
	await page.reload();
	await reloadedFolders;
	await expect(rail.locator('[aria-current="step"]')).toHaveAccessibleName('Library');
	expect(authRequests).toEqual(['/api/auth/session', '/api/auth/session', '/api/auth/session']);
});

for (const outcome of ['closed', 'no-session'] as const) {
	test(`recovers from bootstrap ${outcome} without offering to recreate the admin`, async ({
		page
	}) => {
		const state = await mockSetup(page, true);
		state.bootstrapOutcome = outcome;
		await page.goto('/setup');
		await login(page, 'Create admin');
		await expect(page.getByRole('heading', { name: 'Admin login' })).toBeVisible();
		await expect(page.getByRole('button', { name: 'Create admin' })).toHaveCount(0);
		await expect(page.getByLabel('Password')).toBeEmpty();
		await expect(page.getByRole('alert')).toContainText(
			outcome === 'closed' ? 'already been created' : 'session could not be opened'
		);
		await expect(page.getByRole('list', { name: 'Setup steps' })).toHaveCount(0);
		if (outcome === 'closed') {
			await login(page);
		} else {
			state.authenticated = true;
			await page.getByRole('button', { name: 'Check setup status' }).click();
		}
		await expect(page.getByRole('list', { name: 'Setup steps' })).toBeVisible();
	});
}
