import { expect, test } from '@playwright/test';
import { mockSetup, movieRoot, tmdbProvider } from './support/setup';

test('requires a current passing test from an enabled metadata provider before continuing', async ({
	page
}) => {
	const state = await mockSetup(page);
	state.steps.set('roots', state.checks.get('roots')!);
	state.folders.push(movieRoot);
	state.metadataProviders.push(
		{ ...tmdbProvider, enabled: false },
		{
			...tmdbProvider,
			id: 'anilist-provider',
			name: 'AniList',
			type: 'anilist',
			baseUrl: 'https://graphql.anilist.co',
			apiKeySet: false
		}
	);
	await page.goto('/setup?step=metadata');
	const next = page.getByRole('button', { name: 'Continue', exact: true });
	const tmdb = page.locator('[aria-labelledby="tmdb-metadata-title"]');
	const anilist = page.locator('[aria-labelledby="anilist-metadata-title"]');
	const testAniList = anilist.getByRole('button', { name: 'Test', exact: true });
	await expect(testAniList).toBeEnabled();
	await expect(next).toBeDisabled();
	// Bypass the native disabled button to verify the handler also rejects the submission.
	await next.evaluate((button) => {
		button.removeAttribute('disabled');
		button.dispatchEvent(new Event('click', { bubbles: true }));
		button.setAttribute('disabled', '');
	});

	await tmdb.getByRole('button', { name: 'Test', exact: true }).click();
	await expect(tmdb.getByText('Test OK', { exact: true })).toBeVisible();
	await expect(next).toBeDisabled();

	state.metadataTestResult.success = false;
	await testAniList.click();
	await expect(anilist.getByText('Test failed', { exact: true })).toBeVisible();
	await expect(next).toBeDisabled();

	state.metadataTestResult.success = true;
	await testAniList.click();
	await expect(next).toBeEnabled();

	const retest = Promise.withResolvers<void>();
	await page.route(
		'**/api/settings/metadata-providers/anilist-provider/test',
		async (route) => {
			await retest.promise;
			await route.fulfill({ status: 503, json: { message: 'Could not test provider' } });
		},
		{ times: 1 }
	);
	await testAniList.click();
	await expect(anilist.getByRole('button', { name: 'Testing', exact: true })).toBeDisabled();
	await expect(next).toBeDisabled();
	retest.resolve();
	await expect(testAniList).toBeEnabled();
	await expect(next).toBeDisabled();

	await testAniList.click();
	await expect(next).toBeEnabled();
	await anilist.getByLabel('Base URL').fill('https://new-anilist.example');
	await anilist.getByRole('button', { name: 'Save', exact: true }).click();
	await expect(testAniList).toBeEnabled();
	await expect(next).toBeDisabled();
	expect(state.metadataProviders[1].baseUrl).toBe('https://new-anilist.example');
	expect(state.submissions).toEqual([]);

	await testAniList.click();
	await expect(next).toBeEnabled();
	await next.click();
	await expect(page).toHaveURL(/\/setup\?step=indexer$/);
	expect(state.submissions).toEqual([{ id: 'tmdb', skip: false }]);
});
