<script lang="ts">
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import UploadIcon from '@lucide/svelte/icons/upload';
	import XIcon from '@lucide/svelte/icons/x';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import { cancellable, deletable, manualImportable, retryable } from './activityDisplay';
	import type { DownloadActivity } from '$lib/settings/types';

	interface Props {
		activity: DownloadActivity;
		canManage: boolean;
		cancellingId?: string;
		retryingId?: string;
		deletingId?: string;
		onManualImport: (_activity: DownloadActivity) => void;
		onCancel: (_activity: DownloadActivity) => void;
		onRetry: (_activity: DownloadActivity) => void;
		onDelete: (_activity: DownloadActivity) => void;
	}

	let {
		activity,
		canManage,
		cancellingId,
		retryingId,
		deletingId,
		onManualImport,
		onCancel,
		onRetry,
		onDelete
	}: Props = $props();
</script>

{#if canManage && retryable(activity)}
	<IconButton
		icon={RefreshCwIcon}
		label={`Retry ${activity.releaseTitle}`}
		tooltip="Retry"
		disabled={retryingId === activity.id}
		aria-busy={retryingId === activity.id}
		onclick={() => onRetry(activity)}
	/>
{/if}
{#if canManage && manualImportable(activity)}
	<IconButton
		icon={UploadIcon}
		label={`Manual import ${activity.releaseTitle}`}
		tooltip="Manual import"
		onclick={() => onManualImport(activity)}
	/>
{/if}
{#if canManage && cancellable(activity)}
	<IconButton
		icon={cancellingId === activity.id ? RefreshCwIcon : XIcon}
		label={`Cancel ${activity.releaseTitle}`}
		tooltip="Cancel"
		variant="destructive"
		disabled={cancellingId === activity.id}
		onclick={() => onCancel(activity)}
	/>
{/if}
{#if canManage && deletable(activity)}
	<IconButton
		icon={deletingId === activity.id ? RefreshCwIcon : TrashIcon}
		label={`Delete ${activity.releaseTitle}`}
		tooltip="Delete"
		variant="destructive"
		disabled={deletingId === activity.id}
		confirm={{
			title: 'Delete activity',
			description: `Delete download activity "${activity.releaseTitle}"?`,
			confirmLabel: 'Delete activity'
		}}
		onclick={() => onDelete(activity)}
	/>
{/if}
