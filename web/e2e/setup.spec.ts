import { expect, test } from '@playwright/test';
import { login, mockSetup, movieRoot, tmdbProvider } from './support/setup';

test('uses the setup rail to show step names, without visible step title blocks', async ({
	page
}) => {
	await mockSetup(page);
	await page.setViewportSize({ width: 375, height: 812 });
	await page.goto('/movies');
	await expect(page).toHaveURL(/\/setup\?step=library$/);
	await expect(page.getByRole('navigation')).toHaveCount(0);
	const rail = page.getByRole('list', { name: 'Setup steps' });
	const steps = rail.getByRole('link');
	await expect(steps).toHaveCount(4);
	const titles = ['Library', 'Metadata', 'Indexer', 'Downloads'];
	for (const [index, title] of titles.entries()) {
		await expect(steps.nth(index)).toHaveAccessibleName(title);
		await expect(steps.nth(index)).toHaveAccessibleDescription(index === 0 ? 'Current' : 'Pending');
	}
	await expect(steps.first()).toHaveAttribute('aria-current', 'step');
	const panel = page.locator('#setup-step-panel');
	const panelPosition = await panel.evaluate((element) => {
		const { left, top } = element.getBoundingClientRect();
		return { left, top };
	});
	const rows = await rail.getByRole('listitem').evaluateAll((items) =>
		items.map((item) => {
			const { left, right, top } = item.getBoundingClientRect();
			return { left, right, top };
		})
	);
	for (const [index, row] of rows.entries()) {
		expect(row.left).toBe(rows[0].left);
		expect(row.right).toBeLessThan(panelPosition.left);
		if (index > 0) expect(row.top).toBeGreaterThan(rows[index - 1].top);
	}
	expect(rows[0].top).toBe(panelPosition.top);
	await expect(page.getByRole('button', { name: 'Continue', exact: true })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Skip', exact: true })).toHaveCount(0);
	const { clientWidth, scrollWidth } = await page.evaluate(() => ({
		clientWidth: document.documentElement.clientWidth,
		scrollWidth: document.documentElement.scrollWidth
	}));
	expect(scrollWidth).toBeLessThanOrEqual(clientWidth);
	await expect(page.getByRole('heading', { name: 'Set up Mema' })).toBeVisible();
	await expect(panel.getByRole('heading', { name: 'Root Paths' })).toBeVisible();
	await expect(panel).toHaveAccessibleName('Library');
	await expect(panel.getByRole('heading', { level: 2, name: 'Library', exact: true })).toHaveClass(
		'sr-only'
	);
	await expect(panel.getByRole('heading', { level: 1 })).toHaveCount(0);
	await expect(panel.getByText('Settings', { exact: true })).toHaveCount(0);
});

test('reveals and scrolls to the preferred folder under a hidden ancestor', async ({ page }) => {
	await mockSetup(page);
	const hidden = '/media/.private';
	const preferred = `${hidden}/movies`;
	const listings: Record<string, string[]> = {
		'/': ['media'],
		'/media': [...Array.from({ length: 20 }, (_, i) => `folder-${i}`), '.private'],
		[hidden]: ['movies'],
		[preferred]: []
	};
	await page.route('**/api/settings/library/folder-options*', (route) => {
		const currentPath = new URL(route.request().url()).searchParams.get('path') ?? preferred;
		const entries = listings[currentPath].map((name) => ({
			name,
			path: `${currentPath.replace(/\/$/, '')}/${name}`
		}));
		return route.fulfill({ json: { currentPath, entries } });
	});
	await page.goto('/setup?step=library');
	await page.getByRole('button', { name: 'Add library folder' }).click();
	const modal = page.getByRole('dialog', { name: 'Add library folder' });
	const tree = modal.getByRole('tree', { name: 'Server folders' });
	await expect(modal.getByRole('switch', { name: 'Show hidden' })).toBeChecked();
	const hiddenIcon = tree.getByRole('button', { name: '.private', exact: true }).locator('svg');
	await expect(hiddenIcon).toHaveCSS('opacity', '0.45');
	const selected = tree.getByRole('treeitem', { name: 'movies', selected: true });
	await expect(selected).toBeInViewport({ ratio: 1 });
	expect(await tree.evaluate((element) => element.scrollTop)).toBeGreaterThan(0);
});

test('shows optional path mappings and retries Library validation', async ({ page }) => {
	const state = await mockSetup(page);
	await page.goto('/setup?step=library');
	await expect(page.getByRole('heading', { name: 'Path Mappings' })).toBeVisible();
	await expect(page.getByText('No paths have been defined.')).toBeVisible();
	const next = page.getByRole('button', { name: 'Continue', exact: true });
	await expect(next).toBeDisabled();
	const tooltip = page.locator('[data-slot="tooltip-content"]');
	await next.hover();
	await expect(tooltip).toBeVisible();
	await expect(tooltip).toContainText('Add a root path to continue.');
	await next.press('Enter');
	expect(state.submissions).toEqual([]);
	await expect(page.getByRole('heading', { name: 'Library', exact: true })).toHaveCount(1);
	await expect(page.getByRole('button', { name: 'Add path', exact: true })).toBeVisible();

	await page.getByRole('button', { name: 'Add library folder' }).click();
	const modal = page.getByRole('dialog', { name: 'Add library folder' });
	const type = modal.getByRole('button', { name: 'Folder type' });
	await type.click();
	await page.getByRole('option', { name: 'Series' }).click();
	await modal.getByRole('switch', { name: 'Manual only' }).click();
	const tree = modal.getByRole('tree', { name: 'Server folders' });
	const showHidden = modal.getByRole('switch', { name: 'Show hidden' });
	const hidden = tree.getByRole('treeitem', { name: '.private', exact: true });
	await expect(showHidden).not.toBeChecked();
	await expect(hidden).toHaveCount(0);
	await showHidden.click();
	await expect(showHidden).toBeChecked();
	await expect(hidden).toBeVisible();
	await hidden.getByRole('button', { name: '.private', exact: true }).click();
	await showHidden.click();
	await expect(showHidden).not.toBeChecked();
	await expect(hidden).toHaveCount(0);
	await expect(tree.getByRole('treeitem', { name: 'media', selected: true })).toBeVisible();
	const movies = tree.getByRole('button', { name: 'movies', exact: true });
	const media = tree.getByRole('button', { name: 'media', exact: true });
	await media.dblclick();
	await expect(movies).toHaveCount(0);
	await media.press('ArrowRight');
	await expect(movies).toBeVisible();
	await media.press('ArrowDown');
	await expect(movies).toBeFocused();
	await movies.press('Enter');
	const create = modal.getByRole('button', { name: 'Create folder', exact: true });
	const add = modal.getByRole('button', { name: 'Add and scan' });
	const createBox = (await create.boundingBox())!;
	const addBox = (await add.boundingBox())!;
	expect(createBox.x).toBeLessThan(addBox.x);
	expect(createBox.y).toBeCloseTo(addBox.y);
	expect(createBox.height).toBe(addBox.height);
	await create.click();
	const draft = tree.getByRole('treeitem', { name: 'New folder', selected: true, level: 4 });
	const name = draft.getByRole('textbox', { name: 'New folder name' });
	await expect(name).toBeFocused();
	await expect(name).toHaveValue('New folder');
	await expect(add).toBeDisabled();
	await name.press('Escape');
	await expect(create).toBeFocused();
	await expect(draft).toHaveCount(0);
	await create.click();
	await name.pressSequentially('.Shows');
	await expect(name).toHaveValue('.Shows');
	await name.press('Enter');
	const path = `${movieRoot.path}/.Shows`;
	await expect(showHidden).toBeChecked();
	await expect(tree.getByRole('treeitem', { name: '.Shows', selected: true })).toBeVisible();
	await expect(modal.getByText(path, { exact: true })).toBeVisible();
	expect(state.folders).toEqual([]);
	await modal.getByRole('button', { name: 'Add and scan' }).click();
	await expect(next).toBeEnabled();
	expect(state.folders).toEqual([{ ...movieRoot, path, kind: 'series', manual: true }]);

	const check = state.checks.get('roots')!;
	Object.assign(check, { ok: false, message: 'No accessible root path.' });
	await next.click();
	await expect(next).toBeEnabled();
	await page.getByRole('heading', { name: 'Set up Mema' }).hover();
	await next.hover();
	await expect(tooltip).toContainText('No accessible root path.');
	await expect(page.getByRole('alert')).toContainText('No accessible root path.');
	check.ok = true;
	await next.click();
	await expect(page).toHaveURL(/\/setup\?step=metadata$/);
	await page.goBack();
	await expect(page).toHaveURL(/\/setup\?step=library$/);
	await expect(next).toBeEnabled();
});

test('only lets passed and skipped setup steps be revisited from the rail', async ({ page }) => {
	const state = await mockSetup(page);
	state.folders.push(movieRoot);
	state.steps.set('downloadClient', {
		id: 'downloadClient',
		ok: false,
		skipped: true,
		message: 'Skipped'
	});
	await page.goto('/setup');
	await expect(page).toHaveURL(/\/setup\?step=library$/);
	const rail = page.getByRole('list', { name: 'Setup steps' });
	const library = rail.getByRole('link', { name: 'Library' });
	const metadata = rail.getByRole('link', { name: 'Metadata' });
	const indexer = rail.getByRole('link', { name: 'Indexer' });
	const downloads = rail.getByRole('link', { name: 'Downloads' });
	const current = rail.locator('[aria-current="step"]');
	const next = page.getByRole('button', { name: 'Continue', exact: true });

	await expect(library).toHaveAttribute('aria-current', 'step');
	for (const pending of [library, metadata, indexer]) {
		await expect(pending).toBeDisabled();
		await expect(pending).not.toHaveAttribute('href');
		await pending.click({ force: true });
		await expect(page).toHaveURL(/\/setup\?step=library$/);
	}
	await page.getByRole('button', { name: 'Log out' }).focus();
	await page.keyboard.press('Tab');
	await expect(downloads).toBeFocused();
	await expect(downloads).toHaveAccessibleDescription('Skipped');
	expect(state.submissions).toEqual([]);

	await next.click();
	await expect(current).toHaveAccessibleName('Metadata');
	await expect(metadata).toBeDisabled();
	await expect(library).toBeEnabled();
	await expect(library).toHaveAccessibleDescription('Passed');
	await library.click();
	await expect(current).toHaveAccessibleName('Library');
	const clients = page.waitForRequest('**/api/settings/download-clients');
	await downloads.press('Enter');
	await clients;
	await expect(downloads).toBeFocused();
	await expect(page).toHaveURL(/\/setup\?step=downloads$/);
	await page.reload();
	await expect(current).toHaveAccessibleName('Downloads');
	await expect(page.getByRole('button', { name: 'Add download client' })).toBeVisible();
	expect(state.submissions).toEqual([{ id: 'roots', skip: false }]);
	await next.click();
	await expect(current).toHaveAccessibleName('Metadata');
	await expect(downloads).toHaveAccessibleDescription('Passed');
});

test('retries failures in place, resumes progress, and opens Mema on server completion', async ({
	page
}) => {
	const state = await mockSetup(page);
	state.folders.push(movieRoot);
	state.metadataProviders.push({ ...tmdbProvider });
	Object.assign(state.checks.get('tmdb')!, { ok: false, message: 'Configure and save TMDB.' });
	await page.goto('/setup');
	const rail = page.getByRole('list', { name: 'Setup steps' });
	const current = rail.locator('[aria-current="step"]');
	const next = page.getByRole('button', { name: 'Continue', exact: true });
	const skip = page.getByRole('button', { name: 'Skip', exact: true });
	const metadata = page.waitForRequest('**/api/settings/metadata-providers');
	await next.click();
	await metadata;
	await expect(skip).toHaveCount(0);
	const testTmdb = page
		.locator('[aria-labelledby="tmdb-metadata-title"]')
		.getByRole('button', { name: 'Test', exact: true });
	await testTmdb.click();
	await next.click();
	await expect(page.getByRole('alert')).toContainText('Configure and save TMDB.');
	await expect(current).toHaveAccessibleName('Metadata');
	await expect(current).toBeDisabled();
	await expect(current).not.toHaveAttribute('href');
	await rail.getByRole('link', { name: 'Library' }).click();
	await expect(page.getByRole('alert')).toHaveCount(0);
	await next.click();
	await expect(current).toHaveAccessibleName('Metadata');
	await expect(page.locator('#setup-step-title')).toBeFocused();
	await page.reload();
	await expect(page.getByRole('alert')).toContainText('Configure and save TMDB.');

	state.unavailable = true;
	await testTmdb.click();
	await next.click();
	await expect(page.getByRole('alert')).toContainText('Could not check setup settings');
	await expect(current).toHaveAccessibleName('Metadata');
	state.unavailable = false;
	state.checks.get('tmdb')!.ok = true;
	const indexers = page.waitForRequest('**/api/settings/indexers');
	await next.click();
	await indexers;
	await expect(page.getByRole('button', { name: 'Add indexer' })).toBeVisible();
	await expect(page.getByText('Profiles and Proxies', { exact: true })).toHaveCount(0);
	await skip.click();
	const indexer = rail.getByRole('link', { name: 'Indexer' });
	await expect(indexer).toBeEnabled();
	await expect(indexer).toHaveAccessibleDescription('Skipped');
	await expect(current).toHaveAccessibleName('Downloads');
	await expect(page).toHaveURL(/\/setup\?step=downloads$/);
	const library = state.checks.get('roots')!;
	Object.assign(library, {
		ok: false,
		message: 'Path mapping row 1 has an inaccessible app folder.'
	});
	await skip.click();
	await expect(current).toHaveAccessibleName('Library');
	await expect(page.getByRole('alert')).toContainText('Path mapping row 1');
	library.ok = true;
	await next.click();
	await expect(page).toHaveURL(/\/discover$/);
	await expect(page.getByRole('navigation').first()).toBeVisible();
});

test('blocks a signed-in non-admin without exposing wizard controls', async ({ page }) => {
	await mockSetup(page, false, 'user');
	await page.goto('/settings/general');
	await expect(page).toHaveURL(/\/setup$/);
	await expect(page.getByRole('heading', { name: 'Setup is incomplete' })).toBeVisible();
	await expect(page.getByRole('button', { name: 'Continue', exact: true })).toHaveCount(0);
	await expect(page.getByRole('button', { name: 'Reset setup' })).toHaveCount(0);
});

test('keeps setup complete across login and requires confirmation to reset', async ({ page }) => {
	const state = await mockSetup(page);
	state.completed = true;
	state.steps = new Map(state.checks);
	await page.goto('/setup');
	await expect(page.getByText('Setup is complete.')).toBeVisible();
	await page.getByRole('button', { name: 'Log out' }).click();
	await login(page);
	await expect(page.getByText('Setup is complete.')).toBeVisible();
	await page.getByRole('button', { name: 'Reset setup' }).click();
	const modal = page.getByRole('dialog', { name: 'Reset setup?' });
	await modal.getByRole('button', { name: 'Cancel' }).click();
	await expect(page.getByText('Setup is complete.')).toBeVisible();
	await page.getByRole('button', { name: 'Reset setup' }).click();
	await modal.getByRole('button', { name: 'Reset setup' }).click();
	await expect(page.locator('#setup-step-panel')).toHaveAccessibleName('Library');
});
