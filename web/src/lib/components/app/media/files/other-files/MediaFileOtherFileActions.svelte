<script lang="ts">
	import CaptionsIcon from '@lucide/svelte/icons/captions';
	import FileOutputIcon from '@lucide/svelte/icons/file-output';
	import SearchIcon from '@lucide/svelte/icons/search';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import UserIcon from '@lucide/svelte/icons/user';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import MediaFileFulfillmentActions from '$lib/components/app/media/files/MediaFileFulfillmentActions.svelte';
	import type { MediaFileDetailRow } from '$lib/components/app/media/files/mediaFileDetails';
	import type { MediaFileRow } from '$lib/components/app/media/files/mediaFiles';
	import type {
		MediaFulfillmentActionRequest,
		MediaItemSubtitle,
		MediaItemSubtitleSelectionRequest
	} from '$lib/settings/types';

	type OtherFile = MediaFileRow['otherFiles'][number];

	interface Props {
		file: OtherFile;
		subtitle?: MediaItemSubtitle;
		languageId?: string;
		subtitleMode: 'embedded' | 'external' | 'mixed';
		canManage: boolean;
		pendingFulfillmentActionKeys?: string[];
		canSearch: boolean;
		onSearch: (_languageId?: string) => void | Promise<void>;
		onManualSearch: (_languageId?: string) => void;
		onDelete: () => void | Promise<void>;
		onUpdateSubtitle: (
			_subtitle: MediaItemSubtitle,
			_request: MediaItemSubtitleSelectionRequest
		) => void | Promise<void>;
		onFulfillmentAction: (_request: MediaFulfillmentActionRequest) => void | Promise<void>;
	}

	let {
		file,
		subtitle,
		languageId,
		subtitleMode,
		canManage,
		pendingFulfillmentActionKeys = [],
		canSearch,
		onSearch,
		onManualSearch,
		onDelete,
		onUpdateSubtitle,
		onFulfillmentAction
	}: Props = $props();

	const fulfillmentRow = $derived.by((): MediaFileDetailRow | undefined =>
		file.type === 'subtitle'
			? {
					key: file.path,
					filePath: undefined,
					otherFileId: file.id,
					trackNumber: '-',
					type: 'subtitle',
					language: languageId ?? '-',
					description: file.path,
					missing: file.state?.visualState === 'missing_placeholder',
					unwanted: file.state?.visualState === 'unwanted',
					...file.state
				}
			: undefined
	);
	const canSearchSubtitle = $derived(file.type === 'subtitle' && file.status === 'missing');

	function updateRetention(retentionMode: 'external' | 'mux') {
		if (!subtitle) return;
		onUpdateSubtitle(subtitle, {
			selected: subtitle.selected,
			retentionMode
		});
	}
</script>

<span class="flex min-h-8 min-w-0 flex-wrap items-center gap-2 lg:justify-end">
	{#if file.type === 'subtitle'}
		{#if fulfillmentRow}
			<MediaFileFulfillmentActions
				row={fulfillmentRow}
				{canManage}
				{pendingFulfillmentActionKeys}
				{onFulfillmentAction}
			/>
		{/if}
		{#if canSearchSubtitle}
			<IconButton
				icon={SearchIcon}
				label="Auto search subtitle"
				disabled={!canManage || !canSearch}
				onclick={() => onSearch(languageId)}
			/>
		{/if}
		<IconButton
			icon={UserIcon}
			label="Manual search subtitle"
			disabled={!canManage || !canSearch}
			onclick={() => onManualSearch(languageId)}
		/>
		{#if subtitle && subtitleMode !== 'external' && subtitle.retentionMode !== 'mux'}
			<IconButton
				icon={CaptionsIcon}
				label="Embed subtitle"
				disabled={!canManage}
				onclick={() => updateRetention('mux')}
			/>
		{/if}
		{#if subtitle && subtitleMode === 'external' && subtitle.retentionMode !== 'external'}
			<IconButton
				icon={FileOutputIcon}
				label="Move subtitle out"
				disabled={!canManage}
				onclick={() => updateRetention('external')}
			/>
		{/if}
	{/if}
	{#if file.status === 'available'}
		<IconButton
			icon={TrashIcon}
			variant="destructive"
			label="Delete other file"
			disabled={!canManage}
			onclick={onDelete}
		/>
	{/if}
</span>
