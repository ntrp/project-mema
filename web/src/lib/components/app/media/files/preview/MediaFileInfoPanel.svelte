<script lang="ts">
	import InfoIcon from '@lucide/svelte/icons/info';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import { Badge } from '$lib/components/ui/badge';
	import {
		mediaFileInfoSections,
		type MediaFilePlaybackStats,
		type MediaFilePreviewInfo
	} from '$lib/components/app/media/files/preview/mediaFilePreviewInfo';

	interface Props {
		info?: MediaFilePreviewInfo;
		playbackStats?: MediaFilePlaybackStats;
		loading: boolean;
		error?: string;
	}

	let { info, playbackStats, loading, error }: Props = $props();
	const sections = $derived(mediaFileInfoSections(info, playbackStats));
</script>

<section
	class="pointer-events-auto grid w-[min(18rem,calc(100vw-3rem))] gap-2 rounded-md border border-white/15 bg-black/75 p-2 font-mono text-xs leading-snug text-white shadow-2xl backdrop-blur-sm"
	aria-label="Media information"
>
	<div class="flex flex-wrap items-center justify-between gap-2">
		<h3 class="m-0 inline-flex items-center gap-1.5 text-[10px] font-semibold text-white uppercase">
			<InfoIcon aria-hidden="true" />
			Media info
		</h3>
		{#if loading}
			<InlineSpinner label="Refreshing" />
		{/if}
	</div>
	{#if error}
		<Notice class="p-2 text-xs">{error}</Notice>
	{/if}
	<div class="grid gap-2">
		{#each sections as section (section.key)}
			<div class="grid content-start gap-1">
				<h4
					class="m-0 inline-flex items-center gap-1.5 text-[10px] font-semibold tracking-normal text-white/80 uppercase"
				>
					{section.title}
					{#if section.action}
						<Badge
							variant={section.action === 'transcode' ? 'pending' : 'success'}
							class="h-4 px-1 font-mono text-[10px] uppercase"
						>
							{section.action}
						</Badge>
					{/if}
				</h4>
				<dl class="m-0 grid gap-1">
					{#each section.rows as row (row.label)}
						<div class="grid grid-cols-[4.6rem_minmax(0,1fr)] gap-1.5">
							<dt class="text-white/75">{row.label}</dt>
							<dd class="m-0 break-anywhere font-medium text-white">{row.value}</dd>
						</div>
					{/each}
				</dl>
			</div>
		{/each}
	</div>
</section>
