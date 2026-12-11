import { expect, test } from '@playwright/test';
import { requireScenario } from './support/gherkin';
import { login, mockSetup } from './support/setup';

test.beforeEach(async ({ page }) => {
	// Login UI scenarios need an existing administrator; do not modify the live database.
	const state = await mockSetup(page);
	state.authenticated = false;
	state.completed = true;
});

test('SCN-AUTH-001 anonymous visitor sees the login experience', async ({ page, request }) => {
	requireScenario('SCN-AUTH-001', 'e2e');

	const session = await request.get('/api/auth/session');
	await expect(session).toBeOK();
	await expect(await session.json()).toMatchObject({ authenticated: false });

	await page.goto('/');
	await expect(page.getByRole('heading', { name: 'Admin login' })).toBeVisible();
	await expect(page.getByLabel('Username')).toBeEmpty();
	await expect(page.getByLabel('Password')).toBeEmpty();
});

test('SCN-AUTH-002 admin signs in with valid credentials', async ({ page }) => {
	requireScenario('SCN-AUTH-002', 'e2e');

	await page.goto('/');
	await login(page);

	await expect(page.getByRole('navigation')).toBeVisible();
	await expect(page.getByRole('link', { name: 'Settings' })).toBeVisible();
	await expect(page.getByRole('link', { name: 'System' })).toBeVisible();
});
