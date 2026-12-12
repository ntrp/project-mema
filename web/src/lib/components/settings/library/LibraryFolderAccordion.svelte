<script lang="ts">
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import ChevronUpIcon from '@lucide/svelte/icons/chevron-up';
	import LibraryScanImportTable from '$lib/components/settings/library/scan/LibraryScanImportTable.svelte';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import SquareIcon from '@lucide/svelte/icons/square';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import { Button } from '$lib/components/ui/button';
	import { Card } from '$lib/components/ui/card';
	import { Label } from '$lib/components/ui/label';
	import { Switch } from '$lib/components/ui/switch';
	import { Badge } from '$lib/components/ui/badge';
	import { mediaBadgeToneClass } from '$lib/components/app/media/shared/mediaBadge';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import type {
		LibraryFolder,
		LibraryFolderKind,
		LibraryMediaKind,
		LibraryScan,
		LibraryScanImportRequest,
		MediaSearchResult,
		MetadataProvider,
		QualityProfileOption
	} from '$lib/settings/types';

	interface Props {
		setup?: boolean;
		folders: LibraryFolder[];
		scansByFolder: Record<string, LibraryScan>;
		openFolderId?: string;
		scanningFolderId?: string;
		qualityProfiles: QualityProfileOption[];
		metadataProviders: MetadataProvider[];
		onScan: (_id: string) => void | Promise<void>;
		onStopScan: (_id: string) => void;
		onManualChange: (_id: string, _manual: boolean) => void | Promise<void>;
		onDelete: (_id: string) => void | Promise<void>;
		onSearchMatch: (
			_kind: LibraryMediaKind,
			_query: string,
			_providerId?: string
		) => Promise<MediaSearchResult[]>;
		onImport: (_scan: LibraryScan, _request: LibraryScanImportRequest) => Promise<void>;
		onResetImport: (_scan: LibraryScan, _itemId: string) => Promise<void>;
	}

	let {
		setup = false,
		folders,
		scansByFolder,
		openFolderId,
		scanningFolderId,
		qualityProfiles,
		metadataProviders,
		onScan,
		onStopScan,
		onManualChange,
		onDelete,
		onSearchMatch,
		onImport,
		onResetImport
	}: Props = $props();

	let opened = $state<Record<string, boolean>>({});

	function isOpened(id: string) {
		return opened[id] ?? openFolderId === id;
	}

	function toggle(id: string) {
		opened[id] = !isOpened(id);
		if (opened[id] && !scansByFolder[id]) {
			void onScan(id);
		}
	}

	function startScan(id: string) {
		opened[id] = true;
		return onScan(id);
	}

	function folderKindLabel(kind: LibraryFolderKind) {
		return kind === 'series' ? 'Series' : 'Movies';
	}
</script>

<div class="grid gap-3">
	{#each folders as folder (folder.id)}
		{@const scan = scansByFolder[folder.id]}
		<Card class="overflow-hidden p-0">
			<div class="flex items-center gap-2 border-b p-2">
				{#snippet folderLabel()}
					<span class="truncate">{folder.path}</span>
					<Badge class={`ml-auto font-bold ${mediaBadgeToneClass(folder.kind)}`}>
						{folderKindLabel(folder.kind)}
					</Badge>
				{/snippet}
				{#if setup}
					<div class="flex min-w-0 flex-1 items-center px-2">{@render folderLabel()}</div>
				{:else}
					<Button
						type="button"
						variant="ghost"
						class="min-w-0 flex-1 justify-start px-2 text-left"
						onclick={() => toggle(folder.id)}
					>
						{#if isOpened(folder.id)}
							<ChevronUpIcon aria-hidden="true" />
						{:else}
							<ChevronDownIcon aria-hidden="true" />
						{/if}
						{@render folderLabel()}
					</Button>
				{/if}
				<div class="flex shrink-0 items-center gap-2">
					<Label for={`library-folder-manual-${folder.id}`} class="text-xs">Manual only</Label>
					<Switch
						id={`library-folder-manual-${folder.id}`}
						checked={folder.manual}
						onCheckedChange={(checked) => onManualChange(folder.id, checked === true)}
					/>
					{#if !setup}
						<IconButton
							label={`Scan ${folder.path}`}
							icon={RefreshCwIcon}
							disabled={scanningFolderId === folder.id}
							onclick={() => startScan(folder.id)}
						/>
						{#if scanningFolderId === folder.id}
							<IconButton
								label={`Stop scanning ${folder.path}`}
								icon={SquareIcon}
								variant="destructive"
								onclick={() => onStopScan(folder.id)}
							/>
						{/if}
					{/if}
					<IconButton
						label={`Delete ${folder.path}`}
						icon={TrashIcon}
						variant="destructive"
						confirm={{
							title: 'Delete library folder',
							description: `Delete library folder "${folder.path}" from settings and remove detected media, metadata, tracks, and history for that root? Files on disk are not removed.`,
							confirmLabel: 'Delete folder'
						}}
						onclick={() => onDelete(folder.id)}
					/>
				</div>
			</div>
			{#if !setup && isOpened(folder.id)}
				<div class="grid gap-3 p-3">
					{#if scanningFolderId === folder.id && !scan}
						<p class="m-0 leading-6">
							<InlineSpinner label="Scanning folder" />
						</p>
					{:else if scan}
						<LibraryScanImportTable
							{scan}
							{qualityProfiles}
							{metadataProviders}
							loading={scanningFolderId === folder.id}
							{onSearchMatch}
							{onImport}
							{onResetImport}
						/>
					{:else}
						<p class="m-0 text-sm leading-6 text-muted-foreground">
							Open or scan this folder to review media.
						</p>
					{/if}
				</div>
			{/if}
		</Card>
	{:else}
		<p class="m-0 text-sm leading-6 text-muted-foreground">No library folders configured</p>
	{/each}
</div>
