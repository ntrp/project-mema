<script lang="ts">
	import { Badge } from '$lib/components/ui/badge';
	import { formatCompactDateTime } from '$lib/settings/dateFormat';
	import type { Indexer, IntegrationTestResponse } from '$lib/settings/types';

	interface Props {
		indexer: Indexer;
		result?: IntegrationTestResponse;
		checking?: boolean;
	}

	let { indexer, result, checking = false }: Props = $props();

	function healthLabel(indexer: Indexer) {
		if (!indexer.enabled) return 'Disabled';
		if (indexer.healthStatus === 'temporary_disabled') return 'Temp blocked';
		if (indexer.healthStatus === 'disabled') return 'Permanently blocked';
		return 'Healthy';
	}

	function detail(indexer: Indexer) {
		if (checking) return 'Checking now';
		if (result) return `${result.message} - ${result.latencyMs} ms`;
		if (indexer.nextCheckAt) return `Next check ${formatCompactDateTime(indexer.nextCheckAt)}`;
		if (indexer.lastError) return indexer.lastError;
		if (indexer.lastQueryAt) return `Last query ${formatCompactDateTime(indexer.lastQueryAt)}`;
		return 'No query yet';
	}

	function healthTone(indexer: Indexer) {
		if (indexer.healthStatus === 'disabled') return 'destructive';
		if (!indexer.enabled) return 'muted';
		if (indexer.healthStatus === 'temporary_disabled') return 'pending';
		return 'success';
	}
</script>

<div class="flex w-full min-w-0 items-center gap-2 whitespace-nowrap" aria-live="polite">
	<Badge variant={healthTone(indexer)}>
		{healthLabel(indexer)}
	</Badge>
	<span class="min-w-0 flex-1 truncate text-xs text-muted-foreground">{detail(indexer)}</span>
	{#if indexer.lastStatusCode}
		<span class="shrink-0 text-xs text-muted-foreground">HTTP {indexer.lastStatusCode}</span>
	{/if}
</div>
