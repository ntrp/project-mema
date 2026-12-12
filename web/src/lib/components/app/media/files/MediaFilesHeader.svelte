<script lang="ts">
	import SectionHeading from '$lib/components/shared/SectionHeading.svelte';
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import FilePenLineIcon from '@lucide/svelte/icons/file-pen-line';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import type { MediaItem } from '$lib/settings/types';

	interface Props {
		item: MediaItem;
		canManage: boolean;
		scanningMediaItemId?: string;
		onRename: () => void;
		onRescanMediaFiles: (_item: MediaItem) => void;
	}

	let { item, canManage, scanningMediaItemId, onRename, onRescanMediaFiles }: Props = $props();
	const scanning = $derived(scanningMediaItemId === item.id);
	const canRename = $derived(canManage && item.filePaths.length > 0 && !!item.mediaFolderPath);
</script>

<SectionHeading title="Files" titleId="media-files-title" class="mb-0">
	{#snippet actions()}
		{#if canManage}
			<div class="flex items-center gap-2">
				<IconButton
					icon={FilePenLineIcon}
					label="Rename files"
					disabled={!canRename}
					onclick={onRename}
				/>
				<IconButton
					icon={RefreshCwIcon}
					label={scanning ? 'Refreshing file metadata' : 'Refresh file metadata'}
					disabled={scanning || !item.mediaFolderPath}
					onclick={() => onRescanMediaFiles(item)}
					aria-busy={scanning}
				/>
			</div>
		{/if}
	{/snippet}
</SectionHeading>
