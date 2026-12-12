<script lang="ts">
	import { tick } from 'svelte';
	import ActivityActions from '$lib/components/app/activity/ActivityActions.svelte';
	import ActivityProgressCell from '$lib/components/app/activity/ActivityProgressCell.svelte';
	import type { DownloadActivity } from '$lib/settings/types';
	import { Progress } from '$lib/components/ui/progress';
	import { Slider } from '$lib/components/ui/slider';
	import { Skeleton } from '$lib/components/ui/skeleton';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import LivePulseDot from '$lib/components/shared/LivePulseDot.svelte';
	import Preview from '../../Preview.svelte';
	import Examples from '../../Examples.svelte';

	let value = $state(64);
	let status = $state<DownloadActivity['status'] | 'removed'>('failed');
	const statusId = $props.id();

	async function showStatus(next: DownloadActivity['status'] | 'removed') {
		document.getElementById(statusId)?.focus();
		// Let the tooltip handle the focus change before its trigger disappears.
		await tick();
		status = next;
	}
	const activity: DownloadActivity = $derived({
		id: 'demo',
		mediaItemId: 'moon',
		mediaTitle: 'Moon Valley',
		mediaType: 'movie',
		releaseTitle: 'Moon Valley',
		status: status === 'removed' ? 'cancelled' : status,
		failureType: 'import',
		progressPercent: value,
		indexerName: 'Sample',
		indexerProtocol: 'torrent',
		downloadClientName: 'Sample',
		downloadUrl: '',
		createdAt: '',
		updatedAt: ''
	});
</script>

<Preview>
	<div class="grid w-full max-w-md gap-3">
		<div class="flex justify-between text-sm font-medium">
			<span>Library scan</span><span>{value}%</span>
		</div>
		<Progress {value} aria-label="Library scan" />
	</div>
	{#snippet controls()}
		<span class="text-sm font-medium">Progress</span>
		<Slider
			class="max-w-72"
			ariaLabel="Progress"
			value={[value]}
			onValueChange={([next]) => (value = next)}
		/>
	{/snippet}
</Preview>

<Examples
	title="Download activity"
	description="Retry the sample download to see its progress. The slider above controls both progress bars."
>
	<span
		id={statusId}
		role="status"
		tabindex="-1"
		class="rounded-sm text-sm focus-visible:outline-2 focus-visible:outline-ring"
		>Moon Valley · {status}</span
	>
	<div class={status === 'removed' ? 'hidden' : 'contents'}>
		{#if status === 'downloading' || status === 'completed'}
			<div class="min-w-32 flex-1"><ActivityProgressCell {activity} /></div>
		{/if}
		<ActivityActions
			{activity}
			canManage
			onRetry={() => showStatus('downloading')}
			onManualImport={() => showStatus('completed')}
			onCancel={() => showStatus('cancelled')}
			onDelete={() => window.requestAnimationFrame(() => showStatus('removed'))}
		/>
	</div>
</Examples>

<Examples title="Indeterminate and live states">
	<InlineSpinner label="Searching releases" />
	<span class="flex items-center gap-2 text-sm"><LivePulseDot />Live</span>
</Examples>
<Examples title="Skeleton">
	<div class="flex w-full max-w-sm items-center gap-4" role="status">
		<span class="sr-only">Loading details</span>
		<Skeleton class="h-24 w-16" />
		<div class="grid flex-1 gap-3">
			<Skeleton class="h-5 w-3/4" />
			<Skeleton class="h-3 w-full" />
			<Skeleton class="h-3 w-1/2" />
		</div>
	</div>
</Examples>
