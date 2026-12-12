<script lang="ts">
	import BanIcon from '@lucide/svelte/icons/ban';
	import { canAbortStatus, statusVariant } from './systemJobDisplay';
	import { Badge } from '$lib/components/ui/badge';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import * as Table from '$lib/components/ui/table';
	import { formatDateTime } from '$lib/settings/dateFormat';
	import type { SystemJob } from '$lib/settings/types';
	import { createRowPulse } from '../cache/rowPulse.svelte';

	interface Props {
		jobs: SystemJob[];
		abortingId?: number;
		onAbort: (_job: SystemJob) => void;
	}

	let { jobs, abortingId, onAbort }: Props = $props();
	const rowPulse = createRowPulse();
	function highlightNewRows() {
		rowPulse.update(jobs.map((job) => `${job.id}:${job.status}`));
	}
	$effect(highlightNewRows);
</script>

<div class="min-h-0 overflow-auto rounded-md border border-border">
	<Table.Root class="min-w-full table-auto border-collapse">
		<Table.Header class="sticky top-0 bg-card">
			<Table.Row>
				<Table.Head class="w-px">Status</Table.Head>
				<Table.Head class="w-px">ID</Table.Head>
				<Table.Head>Kind</Table.Head>
				<Table.Head class="w-px">Queue</Table.Head>
				<Table.Head class="w-px">Attempt</Table.Head>
				<Table.Head>Info</Table.Head>
				<Table.Head class="w-px">Scheduled</Table.Head>
				<Table.Head class="w-px text-right">Actions</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each jobs as job (job.id)}
				{@const rowKey = `${job.id}:${job.status}`}
				<Table.Row class={rowPulse.classFor(rowKey)}>
					<Table.Cell class="w-px">
						<Badge variant={statusVariant(job.status)}>{job.status}</Badge>
					</Table.Cell>
					<Table.Cell class="w-px font-mono text-xs">{job.id}</Table.Cell>
					<Table.Cell class="max-w-60">
						<strong class="block truncate">{job.kind}</strong>
					</Table.Cell>
					<Table.Cell class="w-px">{job.queue}</Table.Cell>
					<Table.Cell class="w-px">{job.attempt}/{job.maxAttempts}</Table.Cell>
					<Table.Cell class="max-w-96">
						<span class="block truncate text-sm text-muted-foreground">{job.infoMessage}</span>
					</Table.Cell>
					<Table.Cell class="w-px">{formatDateTime(job.scheduledAt)}</Table.Cell>
					<Table.Cell class="w-px text-right">
						{#if canAbortStatus(job.status)}
							<IconButton
								icon={BanIcon}
								variant="destructive"
								label="Abort job"
								disabled={abortingId === job.id}
								onclick={() => onAbort(job)}
							/>
						{/if}
					</Table.Cell>
				</Table.Row>
			{:else}
				<Table.Row>
					<Table.Cell colspan={8} class="text-muted-foreground"
						>No jobs match the filters.</Table.Cell
					>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
