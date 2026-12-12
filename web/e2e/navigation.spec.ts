import { expect, test } from '@playwright/test';
import { mockSetup } from './support/setup';

test.beforeEach(async ({ page }) => {
	const state = await mockSetup(page);
	state.completed = true;
	await page.goto('/settings/general');
	await expect(page.locator('#main-content')).toBeVisible();
});

test('one main landmark, a keyboard skip link and named collapsed links', async ({ page }) => {
	await expect(page.getByRole('main')).toHaveCount(1);
	const skip = page.getByRole('link', { name: 'Skip to content' });
	await skip.focus();
	await page.keyboard.press('Enter');
	await expect(page.locator('#main-content')).toBeFocused();
	const menu = page.getByRole('navigation', { name: 'Main' });
	await expect(menu.locator('ul > :not(li)')).toHaveCount(0);
	await expect(menu.getByRole('link', { name: 'General' })).toHaveAttribute('aria-current', 'page');
	const toggle = page.getByRole('button', { name: 'Toggle navigation' });
	await toggle.click();
	await expect(toggle).toHaveAttribute('aria-expanded', 'false');
	await expect(menu.getByRole('link', { name: 'Settings' })).toBeVisible();
	await expect(menu.getByRole('link', { name: 'General' })).toBeHidden();
	await toggle.click();
	await expect(menu.getByRole('link', { name: 'General' })).toBeVisible();
});

test('selecting a destination closes the mobile navigation', async ({ page }) => {
	await page.setViewportSize({ width: 375, height: 812 });
	const toggle = page.getByRole('button', { name: 'Toggle navigation' });
	await expect(toggle).toHaveAttribute('aria-expanded', 'false');
	await toggle.click();
	const menu = page.getByRole('navigation', { name: 'Main' });
	await expect(menu).toBeVisible();
	await menu.getByRole('link', { name: 'Users' }).click();
	await expect(page).toHaveURL(/\/settings\/users$/);
	await expect(menu).toBeHidden();
	await expect(toggle).toHaveAttribute('aria-expanded', 'false');
});

test('keeps settings actions in view and wide tables keyboard scrollable', async ({ page }) => {
	await page.setViewportSize({ width: 375, height: 790 });
	for (const section of ['subtitles', 'download-clients', 'profiles']) {
		await page.goto('/settings/' + section);
		const main = page.locator('#main-content');
		await expect(main.getByRole('heading', { level: 1 })).toBeVisible();
		const table = main.locator('[data-slot=table-container]').first();
		await expect(table).toBeVisible();
		expect(await main.evaluate((element) => element.scrollWidth <= element.clientWidth + 1)).toBe(
			true
		);
		if (section === 'subtitles') {
			await expect(table).toHaveAttribute('tabindex', '0');
			await table.focus();
			await page.keyboard.press('ArrowRight');
			await expect.poll(() => table.evaluate((element) => element.scrollLeft)).toBeGreaterThan(0);
		}
	}
});

test('keeps retention actions visible on a phone', async ({ page }) => {
	await page.setViewportSize({ width: 375, height: 812 });
	await page.route('**/api/system/jobs/overview', (route) =>
		route.fulfill({
			json: {
				schedules: [],
				oneShotJobs: [],
				historySettings: { retentionDays: 30, routineRetentionHours: 12 }
			}
		})
	);
	await page.goto('/system/jobs');
	await expect(page.getByLabel('Retention days')).toHaveValue('30');
	const save = page.getByRole('button', { name: 'Save', exact: true });
	await expect(save).toBeVisible();
	expect(await save.evaluate((node) => node.getBoundingClientRect().right)).toBeLessThanOrEqual(
		375
	);
});
