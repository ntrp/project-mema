<script lang="ts">
	import BackupSettings from '$lib/components/settings/system/backups/BackupSettings.svelte';
	import SystemEventsSettings from '$lib/components/settings/system/events/SystemEventsSettings.svelte';
	import IndexerSearchCacheSettings from '$lib/components/settings/system/cache/IndexerSearchCacheSettings.svelte';
	import MetadataCacheSettings from '$lib/components/settings/system/cache/MetadataCacheSettings.svelte';
	import SystemJobsSettings from '$lib/components/settings/system/jobs/SystemJobsSettings.svelte';
	import SystemLogFilesSettings from '$lib/components/settings/system/logs/SystemLogFilesSettings.svelte';
	import SystemLogsSettings from '$lib/components/settings/system/logs/SystemLogsSettings.svelte';
	import SystemStatusSettings from '$lib/components/settings/system/SystemStatusSettings.svelte';
	import DLNASystemPanel from './dlna/DLNASystemPanel.svelte';
	import LivePulseDot from '$lib/components/shared/LivePulseDot.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import PageHeading from '$lib/components/shared/PageHeading.svelte';
	import type {
		IndexerSearchCacheEntry,
		IndexerSearchResponse,
		MetadataCacheEntry,
		MetadataCacheResponse,
		SystemSection
	} from '$lib/settings/types';

	interface Props {
		activeSection: SystemSection;
		indexerSearch: IndexerSearchResponse;
		metadataCache: MetadataCacheResponse;
		loadingIndexerSearch: boolean;
		loadingMetadataCache: boolean;
		clearingIndexerSearchCache: boolean;
		clearingMetadataCache: boolean;
		onClearIndexerSearchCache: () => void | Promise<void>;
		onClearIndexerSearchCachePattern: (_pattern: string) => void | Promise<void>;
		onDeleteIndexerSearchCacheEntry: (_entry: IndexerSearchCacheEntry) => void | Promise<void>;
		onClearIndexerSearchHistory: () => void | Promise<void>;
		onLoadMoreIndexerSearchCache: () => void | Promise<void>;
		onLoadMoreIndexerSearchHistory: () => void | Promise<void>;
		onClearMetadataCache: () => void | Promise<void>;
		onClearMetadataCachePattern: (_pattern: string) => void | Promise<void>;
		onDeleteMetadataCacheEntry: (_entry: MetadataCacheEntry) => void | Promise<void>;
		onClearMetadataSearchHistory: () => void | Promise<void>;
		onLoadMoreMetadataCache: () => void | Promise<void>;
		onLoadMoreMetadataSearchHistory: () => void | Promise<void>;
	}

	let {
		activeSection,
		indexerSearch,
		metadataCache,
		loadingIndexerSearch,
		loadingMetadataCache,
		clearingIndexerSearchCache,
		clearingMetadataCache,
		onClearIndexerSearchCache,
		onClearIndexerSearchCachePattern,
		onDeleteIndexerSearchCacheEntry,
		onClearIndexerSearchHistory,
		onLoadMoreIndexerSearchCache,
		onLoadMoreIndexerSearchHistory,
		onClearMetadataCache,
		onClearMetadataCachePattern,
		onDeleteMetadataCacheEntry,
		onClearMetadataSearchHistory,
		onLoadMoreMetadataCache,
		onLoadMoreMetadataSearchHistory
	}: Props = $props();
	let logsConnected = $state(false);
	let indexerCachePattern = $state('');
	let metadataCachePattern = $state('');

	const titles: Record<SystemSection, string> = {
		status: 'Status',
		backups: 'Backups',
		dlna: 'DLNA',
		indexing: 'Indexing',
		metadata: 'Metadata',
		jobs: 'Jobs',
		events: 'Events',
		logs: 'Logs'
	};
</script>

<section aria-labelledby="system-title">
	<PageHeading eyebrow="System" title={titles[activeSection]} titleId="system-title">
		{#if activeSection === 'logs'}
			<span role="status" class="inline-flex items-center gap-2">
				{#if logsConnected}<LivePulseDot />{/if}
				<Badge variant={logsConnected ? 'success' : 'pending'}
					>{logsConnected ? 'Log stream connected' : 'Log stream reconnecting'}</Badge
				>
			</span>
		{/if}
	</PageHeading>
	<div class="space-y-4">
		{#if activeSection === 'status'}
			<SystemStatusSettings />
		{:else if activeSection === 'backups'}
			<BackupSettings />
		{:else if activeSection === 'dlna'}
			<DLNASystemPanel />
		{:else if activeSection === 'indexing'}
			<IndexerSearchCacheSettings
				search={indexerSearch}
				bind:pattern={indexerCachePattern}
				clearing={clearingIndexerSearchCache}
				loading={loadingIndexerSearch}
				onClearAll={onClearIndexerSearchCache}
				onClearPattern={onClearIndexerSearchCachePattern}
				onDeleteEntry={onDeleteIndexerSearchCacheEntry}
				onClearHistory={onClearIndexerSearchHistory}
				onLoadMoreCache={onLoadMoreIndexerSearchCache}
				onLoadMoreHistory={onLoadMoreIndexerSearchHistory}
			/>
		{:else if activeSection === 'metadata'}
			<MetadataCacheSettings
				cache={metadataCache}
				bind:pattern={metadataCachePattern}
				clearing={clearingMetadataCache}
				loading={loadingMetadataCache}
				onClearAll={onClearMetadataCache}
				onClearPattern={onClearMetadataCachePattern}
				onDeleteEntry={onDeleteMetadataCacheEntry}
				onClearHistory={onClearMetadataSearchHistory}
				onLoadMoreCache={onLoadMoreMetadataCache}
				onLoadMoreHistory={onLoadMoreMetadataSearchHistory}
			/>
		{:else if activeSection === 'jobs'}
			<SystemJobsSettings />
		{:else if activeSection === 'events'}
			<SystemEventsSettings />
		{:else}
			<SystemLogsSettings onConnectionChange={(connected) => (logsConnected = connected)} />
			<SystemLogFilesSettings />
		{/if}
	</div>
</section>
