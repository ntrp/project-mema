import { vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { mountAction } from '$lib/components/shared/actions/actionTestHarness';
import { emptyIndexerSearch, emptyMetadataCache } from '$lib/settings/api';
import type { SystemSection } from '$lib/settings/types';
import SystemArea from '$lib/components/app/system/SystemArea.svelte';

export const time = '2026-07-03T00:00:00Z';
export const button = (name: string) => page.getByRole('button', { name, exact: true });
export async function activate(name: string) {
	button(name).element().focus();
	await userEvent.keyboard('{Enter}');
}

export function systemProps(activeSection: SystemSection) {
	return {
		activeSection,
		indexerSearch: emptyIndexerSearch(),
		metadataCache: emptyMetadataCache(),
		loadingIndexerSearch: false,
		loadingMetadataCache: false,
		clearingIndexerSearchCache: false,
		clearingMetadataCache: false,
		onClearIndexerSearchCache: vi.fn(),
		onClearIndexerSearchCachePattern: vi.fn(),
		onDeleteIndexerSearchCacheEntry: vi.fn(),
		onClearIndexerSearchHistory: vi.fn(),
		onLoadMoreIndexerSearchCache: vi.fn(),
		onLoadMoreIndexerSearchHistory: vi.fn(),
		onClearMetadataCache: vi.fn(),
		onClearMetadataCachePattern: vi.fn(),
		onDeleteMetadataCacheEntry: vi.fn(),
		onClearMetadataSearchHistory: vi.fn(),
		onLoadMoreMetadataCache: vi.fn(),
		onLoadMoreMetadataSearchHistory: vi.fn()
	};
}

export function mountSystem(props: ReturnType<typeof systemProps>) {
	return mountAction(SystemArea, props);
}
