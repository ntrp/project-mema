import { expect, test, type Page } from '@playwright/test';
import { mockSetup } from './support/setup';

const quality = {
	qualityId: 'cam',
	name: 'CAM',
	sortOrder: 1,
	minimumSizeMbPerMinute: 0,
	preferredSizeMbPerMinute: 8,
	maximumSizeMbPerMinute: 25
};
const endpoint = '**/api/settings/quality-sizes';
const slider = (page: Page, name: string) =>
	page.getByRole('slider', { name: 'CAM size limits ' + name });
const input = (page: Page, name: string) =>
	page.getByRole('spinbutton', { name: 'CAM ' + name + ' size GiB per hour' });

test.beforeEach(async ({ page }) => {
	const state = await mockSetup(page);
	state.completed = true;
});

test('shows progress through the view request, settles and responds to Back', async ({ page }) => {
	let finish!: () => void;
	const wait = new Promise<void>((resolve) => {
		finish = resolve;
	});
	await page.route(endpoint, async (route) => {
		await wait;
		await route.fulfill({ json: { qualities: [quality] } });
	});
	await page.goto('/settings/general');
	const nav = page.getByRole('navigation', { name: 'Main' });
	const main = page.locator('#main-content');
	await nav.getByRole('link', { name: 'Quality', exact: true }).click();
	const loading = page.getByText('Loading view…', { exact: true });
	try {
		await expect(main).toHaveAttribute('aria-busy', 'true');
		await expect(loading).toHaveCSS('opacity', '1');
	} finally {
		finish();
	}
	await expect(slider(page, 'minimum')).toBeVisible();
	await expect(main).toHaveAttribute('aria-busy', 'false');
	await expect(loading).toHaveCount(0);
	await page.goBack();
	await expect(page).toHaveURL(/settings\/general$/);
});

test('drags one small limit, handles keyboard bounds and saves only the edited value', async ({
	page
}) => {
	let saved: unknown;
	await page.route(endpoint, (route) => {
		if (route.request().method() === 'PUT') saved = route.request().postDataJSON();
		return route.fulfill({ json: { qualities: [quality] } });
	});
	await page.goto('/settings/quality');
	const thumb = slider(page, 'preferred');
	await expect(thumb).toHaveAttribute('aria-valuenow', '0.47');
	await thumb.click();
	await expect(thumb).toHaveAttribute('aria-valuenow', '0.47');
	const position = await thumb.boundingBox();
	if (!position) throw new Error('Preferred handle is missing');
	await page.mouse.move(position.x + 12, position.y + 12);
	await page.mouse.down();
	await page.mouse.move(position.x + 43, position.y + 12, { steps: 6 });
	await page.mouse.up();
	await expect
		.poll(async () => Number(await input(page, 'preferred').inputValue()))
		.toBeGreaterThan(0.47);
	await expect(slider(page, 'minimum')).toHaveAttribute('aria-valuenow', '0');
	await expect(slider(page, 'maximum')).toHaveAttribute('aria-valuenow', '1.46');
	await thumb.press('End');
	await thumb.press('ArrowRight');
	await expect(thumb).toHaveAttribute('aria-valuenow', '1.46');
	const editor = input(page, 'preferred');
	await editor.fill('');
	await editor.pressSequentially('1.25');
	await expect(thumb).toHaveAttribute('aria-valuenow', '1.25');
	await editor.fill('0.75');
	await expect(thumb).toHaveAttribute('aria-valuenow', '0.75');
	await page.getByRole('button', { name: 'Save sizes' }).click();
	await expect(page.getByText('Quality sizes saved')).toBeVisible();
	expect(saved).toEqual({
		qualities: [
			{
				qualityId: 'cam',
				minimumSizeMbPerMinute: 0,
				preferredSizeMbPerMinute: 12.8,
				maximumSizeMbPerMinute: 25
			}
		]
	});
});

test('keeps coincident handles reachable and scrolls the page over numeric fields on a phone', async ({
	page
}) => {
	await page.setViewportSize({ width: 375, height: 720 });
	const qualities = Array.from({ length: 12 }, (_, i) => ({
		...quality,
		qualityId: 'cam' + i,
		name: i ? 'CAM ' + i : 'CAM',
		preferredSizeMbPerMinute: null,
		maximumSizeMbPerMinute: null
	}));
	await page.route(endpoint, (route) => route.fulfill({ json: { qualities } }));
	await page.goto('/settings/quality');
	const preferred = slider(page, 'preferred'),
		maximum = slider(page, 'maximum');
	await expect(maximum).toHaveAttribute('aria-valuetext', 'Unlimited');
	const a = await preferred.boundingBox(),
		b = await maximum.boundingBox();
	if (!a || !b) throw new Error('Handles missing');
	expect(a.x + a.width).toBeLessThanOrEqual(b.x);
	expect(b.x + b.width).toBeLessThan(375);
	expect(b.y).toBe(a.y);
	await page.mouse.move(b.x + 12, b.y + 12);
	await page.mouse.down();
	await page.mouse.move(b.x - 40, b.y + 12, { steps: 4 });
	await page.mouse.up();
	await expect
		.poll(async () => Number(await input(page, 'maximum').inputValue()))
		.toBeLessThan(120);
	await expect(preferred).toHaveAttribute('aria-valuetext', 'No preference');
	const field = input(page, 'minimum');
	await field.hover();
	await expect(field).not.toBeFocused();
	await page.mouse.wheel(0, 150);
	await expect.poll(() => page.evaluate(() => window.scrollY)).toBeGreaterThan(0);
	await expect(field).toHaveValue('0.00');
});
