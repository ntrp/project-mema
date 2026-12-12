<script lang="ts">
	import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
	import { Button } from '$lib/components/ui/button';
	import { cn } from '$lib/utils';
	import MediaFileDetailsAccordion from '$lib/components/app/media/files/MediaFileDetailsAccordion.svelte';
	import MediaFileOtherFilesPanel from '$lib/components/app/media/files/other-files/MediaFileOtherFilesPanel.svelte';
	import MediaFilePreviewModal from '$lib/components/app/media/files/preview/MediaFilePreviewModal.svelte';
	import MediaFileRequirementIcon from '$lib/components/app/media/files/MediaFileRequirementIcon.svelte';
	import MediaFileSummaryActions from '$lib/components/app/media/files/MediaFileSummaryActions.svelte';
	import MediaFileDetailStateBadge from './details/MediaFileDetailStateBadge.svelte';
	import { fallbackRequirementStatus } from '$lib/components/app/media/files/mediaFileSummaryStatus';
	import type { MediaFileSummaryProps as Props } from '$lib/components/app/media/file-data/mediaFileComponentTypes';

	let {
		mediaItemId,
		mediaTitle,
		row,
		activityStatus,
		canManage,
		pendingFulfillmentActionKeys = [],
		searching,
		fileLabel = 'Episode file',
		missingLabel = 'No matched file for this episode',
		showSearchActions = true,
		onAutoSearch,
		onManualSearch,
		onSearchSubtitle = async () => {},
		onManualSubtitleSearch = () => {},
		onDeleteSubtitle = async () => {},
		onUpdateSubtitle = async () => {},
		onDeleteTrack = async () => {},
		onFulfillmentAction = async () => {},
		onDelete
	}: Props = $props();
	let detailsOpen = $state(false);
	let previewOpen = $state(false);
	const busy = $derived(
		searching ||
			activityStatus?.status === 'queued' ||
			activityStatus?.status === 'grabbed' ||
			activityStatus?.status === 'downloading'
	);
	const videoStatus = $derived(
		row.requirements?.video ?? fallbackRequirementStatus('Video', row.exists)
	);
	const audioStatus = $derived(
		row.requirements?.audio ?? fallbackRequirementStatus('Audio', row.exists)
	);
	const subtitleStatus = $derived(
		row.requirements?.subtitles ?? fallbackRequirementStatus('Subtitles', row.exists)
	);
</script>

<div
	class={cn(
		'relative rounded-md border bg-card text-card-foreground shadow-xs',
		!row.exists && 'border-dashed bg-muted/30'
	)}
>
	<div
		class="relative grid items-start gap-3 p-4 pb-5 lg:grid-cols-[minmax(260px,1fr)_76px_104px_60px_88px_auto]"
	>
		<div class="grid min-w-0 content-start gap-1">
			<strong class="text-xs font-medium text-muted-foreground uppercase">File</strong>
			<div class="flex flex-wrap items-center gap-2 text-sm font-semibold">
				{#if row.exists}
					<Button
						variant="link"
						aria-expanded={detailsOpen}
						class="h-auto min-h-6 min-w-0 justify-start p-0 text-left font-semibold whitespace-normal after:absolute after:inset-0"
						onclick={() => (detailsOpen = !detailsOpen)}
					>
						<span class="break-anywhere">{row.relativePath}</span>
						<span class="sr-only">{fileLabel} details</span>
					</Button>
					{#if row.requirements?.container}
						<span class="relative"
							><MediaFileDetailStateBadge container={row.requirements.container} /></span
						>
					{/if}
				{:else}
					<span>Missing file</span><span class="sr-only">{missingLabel}</span>
				{/if}
			</div>
		</div>
		<span class="grid content-start gap-1">
			<strong class="text-xs font-medium text-muted-foreground uppercase">Size</strong>
			<span class="text-sm">{row.size}</span>
		</span>
		<span class="grid content-start gap-1">
			<strong class="text-xs font-medium text-muted-foreground uppercase">Quality</strong>
			<span class="text-sm">{row.quality}</span>
		</span>
		<span class="grid content-start gap-1">
			<strong class="text-xs font-medium text-muted-foreground uppercase">Score</strong>
			<span class="text-sm">{row.score}</span>
		</span>
		<span class="grid content-start gap-1">
			<strong class="text-xs font-medium text-muted-foreground uppercase">Status</strong>
			<span class="relative flex items-center gap-1">
				<MediaFileRequirementIcon type="video" status={videoStatus} {row} />
				<MediaFileRequirementIcon type="audio" status={audioStatus} {row} />
				<MediaFileRequirementIcon type="subtitle" status={subtitleStatus} {row} />
			</span>
		</span>
		<MediaFileSummaryActions
			{row}
			{canManage}
			{busy}
			{showSearchActions}
			{onAutoSearch}
			{onManualSearch}
			onPreview={() => (previewOpen = true)}
			{pendingFulfillmentActionKeys}
			{onFulfillmentAction}
			{onDelete}
		/>
		{#if row.exists}
			<span
				class="pointer-events-none absolute bottom-0 left-1/2 z-[2] grid h-4 w-9 -translate-x-1/2 translate-y-1/2 place-items-center rounded-md border border-border bg-card text-muted-foreground"
				aria-hidden="true"
			>
				<ChevronDownIcon class={cn('size-3.5 transition-transform', detailsOpen && 'rotate-180')} />
			</span>
		{/if}
	</div>

	{#if row.exists && detailsOpen}
		<MediaFileDetailsAccordion
			{row}
			{canManage}
			{pendingFulfillmentActionKeys}
			{onDeleteTrack}
			{onFulfillmentAction}
		/>
	{/if}
	<MediaFileOtherFilesPanel
		{row}
		{canManage}
		{pendingFulfillmentActionKeys}
		onSearch={(languageId) => onSearchSubtitle(row, languageId)}
		onManualSearch={(languageId) => onManualSubtitleSearch(row, languageId)}
		{onDeleteSubtitle}
		{onUpdateSubtitle}
		{onFulfillmentAction}
		{onDelete}
	/>
</div>

{#if row.exists && row.path && previewOpen}
	<MediaFilePreviewModal {mediaItemId} {mediaTitle} {row} onClose={() => (previewOpen = false)} />
{/if}
