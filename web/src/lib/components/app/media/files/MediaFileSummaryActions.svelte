<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import CirclePlayIcon from '@lucide/svelte/icons/circle-play';
	import LoaderCircleIcon from '@lucide/svelte/icons/loader-circle';
	import PackageIcon from '@lucide/svelte/icons/package';
	import SearchIcon from '@lucide/svelte/icons/search';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import UserIcon from '@lucide/svelte/icons/user';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import type { MediaFileRow } from '$lib/components/app/media/files/mediaFiles';
	import { mediaFulfillmentActionKey } from '$lib/settings/mediaFulfillmentActionKey';
	import type { MediaFulfillmentActionRequest } from '$lib/settings/types';

	interface Props {
		row: MediaFileRow;
		canManage: boolean;
		busy: boolean;
		pendingFulfillmentActionKeys?: string[];
		showSearchActions?: boolean;
		onAutoSearch: () => void;
		onManualSearch: () => void;
		onPreview: () => void;
		onFulfillmentAction: (
			_row: MediaFileRow,
			_request: MediaFulfillmentActionRequest
		) => void | Promise<void>;
		onDelete: (_row: MediaFileRow) => void;
	}

	let {
		row,
		canManage,
		busy,
		pendingFulfillmentActionKeys = [],
		showSearchActions = true,
		onAutoSearch,
		onManualSearch,
		onPreview,
		onFulfillmentAction,
		onDelete
	}: Props = $props();

	let pendingAction = $state<string | undefined>();
	const remuxRequest = $derived<MediaFulfillmentActionRequest>({
		operation: 'container_remux',
		filePath: row.path,
		targetType: 'video'
	});
	const remuxKey = $derived(mediaFulfillmentActionKey(remuxRequest));
	const remuxAvailable = $derived(
		row.exists && row.path && row.requirements?.container?.state === 'pending'
	);
	const remuxPending = $derived(
		pendingAction === remuxKey || pendingFulfillmentActionKeys.includes(remuxKey)
	);

	function stopActionClick(event: Event) {
		event.stopPropagation();
	}

	function stopActionKeydown(event: KeyboardEvent) {
		event.stopPropagation();
	}

	async function remuxContainer() {
		if (remuxPending) {
			await goto(resolve('/system/jobs'));
			return;
		}
		pendingAction = remuxKey;
		try {
			await onFulfillmentAction(row, remuxRequest);
		} finally {
			if (pendingAction === remuxKey) pendingAction = undefined;
		}
	}
</script>

<div
	role="presentation"
	class="relative flex flex-wrap items-start justify-end gap-2"
	onclick={stopActionClick}
	onkeydown={stopActionKeydown}
>
	{#if showSearchActions}
		<IconButton
			icon={SearchIcon}
			label="Automatic search"
			disabled={!canManage || busy}
			onclick={onAutoSearch}
		/>
		<IconButton icon={UserIcon} label="Manual search" disabled={busy} onclick={onManualSearch} />
	{/if}
	{#if row.exists}
		{#if remuxAvailable}
			<IconButton
				icon={remuxPending ? LoaderCircleIcon : PackageIcon}
				label="Remux container"
				aria-busy={remuxPending}
				disabled={!canManage || !row.path}
				onclick={remuxContainer}
				tooltip={remuxPending ? 'View remux job' : 'Remux container'}
			/>
		{/if}
		<IconButton
			icon={CirclePlayIcon}
			label="Preview file"
			disabled={!row.path}
			onclick={onPreview}
		/>
		<IconButton
			icon={TrashIcon}
			variant="destructive"
			label="Delete file"
			disabled={!canManage || !row.path}
			onclick={() => onDelete(row)}
		/>
	{/if}
</div>
