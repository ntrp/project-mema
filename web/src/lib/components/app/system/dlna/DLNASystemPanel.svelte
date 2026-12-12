<script lang="ts">
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import InlineSpinner from '$lib/components/shared/InlineSpinner.svelte';
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import { Button } from '$lib/components/ui/button';
	import * as Card from '$lib/components/ui/card';
	import DLNADiagnosticsTables from '$lib/components/settings/dlna/DLNADiagnosticsTables.svelte';
	import { createDLNAStatusQuery } from '$lib/components/settings/dlna/dlnaStatus.svelte';
	import type { DLNAStatus } from '$lib/settings/types';

	const statusQuery = createDLNAStatusQuery();
	const status = $derived<DLNAStatus | undefined>(statusQuery.data?.status);
	const loading = $derived(statusQuery.isPending || statusQuery.isFetching);
	const errorMessage = $derived(queryErrorMessage(statusQuery.error));
	const statusCells = $derived([
		{ label: 'State', value: status?.running ? 'Running' : 'Stopped' },
		{ label: 'SSDP', value: status?.lastSsdpEvent ?? 'None' },
		{ label: 'Last SOAP', value: status?.lastSoapAction ?? 'None' },
		{ label: 'Last error', value: status?.lastError ?? 'None' }
	]);

	function queryErrorMessage(error: unknown) {
		if (!error) return '';
		return error instanceof Error ? error.message : 'Could not load DLNA status';
	}
</script>

<Card.Root role="region" aria-label="DLNA runtime diagnostics">
	<Card.Header class="border-b border-border">
		<Card.Title>DLNA</Card.Title>
		<Card.Action>
			<Button
				type="button"
				variant="secondary"
				size="sm"
				disabled={loading}
				onclick={() => void statusQuery.refetch()}
			>
				<RefreshCwIcon aria-hidden="true" class={loading ? 'motion-safe:animate-spin' : ''} />
				Refresh
			</Button>
		</Card.Action>
	</Card.Header>
	<Card.Content class="grid gap-5 pt-5">
		{#if errorMessage}
			<Notice>{errorMessage}</Notice>
		{/if}
		{#if loading && !status}
			<div role="status"><InlineSpinner label="Loading DLNA status" /></div>
		{:else if status}
			<dl class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
				{#each statusCells as cell (cell.label)}
					<div class="grid content-start gap-1">
						<dt class="text-sm text-muted-foreground">{cell.label}</dt>
						<dd class="font-medium wrap-anywhere">{cell.value}</dd>
					</div>
				{/each}
			</dl>
			<DLNADiagnosticsTables {status} />
		{/if}
	</Card.Content>
</Card.Root>
