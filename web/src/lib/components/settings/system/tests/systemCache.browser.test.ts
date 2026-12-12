import { tick } from 'svelte';
import { expect, it, vi, onTestFinished } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { time, button, activate, systemProps, mountSystem } from './systemHarness';

const base = { query: 'Crossing', mediaType: 'movie' as const, createdAt: time };
const expiry = { expiresAt: time, updatedAt: time, expired: false };
const indexer = {
	...base,
	indexerName: 'Local',
	indexerProtocol: 'torrent' as const,
	resultCount: 3
};
const metadata = {
	...base,
	providerName: 'Catalog',
	providerType: 'tmdb' as const,
	cacheKind: 'search' as const,
	year: 2026,
	itemCount: 1
};
const json = '{"name":"Crossing"}';

it('opens an indexer response with the keyboard and copies formatted JSON', async () => {
	const writeText = vi
		.spyOn(globalThis.navigator.clipboard, 'writeText')
		.mockResolvedValue(undefined);
	onTestFinished(() => writeText.mockRestore());
	const props = systemProps('indexing');
	props.indexerSearch.cacheEntries = [{ ...indexer, ...expiry, indexerId: 'indexer' }];
	props.indexerSearch.historyEntries = [
		{ ...indexer, success: true, cacheHit: true, response: json }
	];
	mountSystem(props);
	await expect
		.element(page.getByRole('table', { name: 'Indexer search history' }))
		.toHaveTextContent('Crossing');
	await activate('Show response JSON');
	const dialog = page.getByRole('dialog', { name: 'Response JSON' });
	await expect.element(dialog).toHaveTextContent('Provider response payload');
	await button('Copy').click();
	expect(writeText).toHaveBeenCalledWith(JSON.stringify(JSON.parse(json), null, 2));
	await expect.element(button('Copied')).toBeVisible();
	await userEvent.keyboard('{Escape}');
	await expect.element(dialog).not.toBeInTheDocument();
});

it('preserves non-JSON metadata errors and confirms trimmed eviction patterns', async () => {
	const props = systemProps('metadata');
	props.metadataCache.entries = [{ ...metadata, ...expiry, providerId: 'provider' }];
	props.metadataCache.historyEntries = [
		{ ...metadata, success: false, cacheHit: false, response: '', error: 'Offline' }
	];
	mountSystem(props);
	await button('Show response JSON').click();
	const response = page.getByRole('dialog', { name: 'Response JSON' });
	await expect.element(response).toHaveTextContent('Offline');
	await userEvent.keyboard('{Escape}');
	const field = page.getByRole('textbox', { name: 'Evict by regex' });
	await expect.element(button('Evict')).toBeDisabled();
	await field.fill('  ^Cross  ');
	await userEvent.keyboard('{Enter}');
	await button('Cancel').click();
	expect(props.onClearMetadataCachePattern).not.toHaveBeenCalled();
	await button('Evict').click();
	await page
		.getByRole('dialog', { name: 'Evict cache entries' })
		.getByRole('button', { name: 'Evict' })
		.click();
	expect(props.onClearMetadataCachePattern).toHaveBeenCalledWith('^Cross');
	await expect.element(field).toHaveValue('');
});

it('loads one more history page for repeated scroll events while the first request is pending', async () => {
	const props = systemProps('indexing');
	props.indexerSearch.historyEntries = [
		{ ...indexer, success: true, cacheHit: false, response: json }
	];
	props.indexerSearch.historyTotalEntries = 2;
	let resolve!: () => void;
	const request = new Promise<void>((done) => {
		resolve = done;
	});
	props.onLoadMoreIndexerSearchHistory.mockReturnValue(request);
	mountSystem(props);
	await tick();
	const frame = page.getByText('Scroll for more').element().parentElement!;
	frame.scrollTop = frame.scrollHeight;
	frame.dispatchEvent(new Event('scroll'));
	frame.dispatchEvent(new Event('scroll'));
	await tick();
	expect(frame.textContent).toContain('Loading more...');
	expect(props.onLoadMoreIndexerSearchHistory).toHaveBeenCalledOnce();
	resolve();
	await expect.element(page.getByText('Scroll for more')).toBeVisible();
});
