<script lang="ts">
	import BanIcon from '@lucide/svelte/icons/ban';
	import ScrollTextIcon from '@lucide/svelte/icons/scroll-text';
	import { Badge } from '$lib/components/ui/badge';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import * as Table from '$lib/components/ui/table';
	import { formatDateTime } from '$lib/settings/dateFormat';
	import type { SystemJobExecution } from '$lib/settings/types';
	import { createRowPulse } from '../cache/rowPulse.svelte';
	import SystemJobProgress from './SystemJobProgress.svelte';
	import { canAbortStatus, executionMessage, statusVariant } from './systemJobDisplay';

	interface Props {
		jobs: SystemJobExecution[];
		abortingId?: number;
		loadingLogsId?: number;
		onAbort: (id: number) => void;
		onLogs: (execution: SystemJobExecution) => void;
	}

	let { jobs, abortingId, loadingLogsId, onAbort, onLogs }: Props = $props();

	const rowPulse = createRowPulse();
	function highlightNewRows() {
		rowPulse.update(jobs.map((job) => String(job.riverJobId)));
	}
	$effect(highlightNewRows);
</script>

<div class="overflow-auto rounded-md border border-border">
	<Table.Root class="min-w-full table-auto border-collapse">
		<Table.Header class="bg-card">
			<Table.Row>
				<Table.Head class="w-px">Status</Table.Head>
				<Table.Head class="w-px">ID</Table.Head>
				<Table.Head>Kind</Table.Head>
				<Table.Head class="w-px">Queue</Table.Head>
				<Table.Head>Progress</Table.Head>
				<Table.Head class="w-px">Scheduled</Table.Head>
				<Table.Head class="w-px text-right">Actions</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each jobs as job (job.riverJobId)}
				<Table.Row class={rowPulse.classFor(String(job.riverJobId))}>
					<Table.Cell class="w-px">
						<Badge variant={statusVariant(job.status)}>{job.status}</Badge>
					</Table.Cell>
					<Table.Cell class="w-px font-mono text-xs">{job.riverJobId}</Table.Cell>
					<Table.Cell class="max-w-72">
						<strong class="block truncate">{job.kind}</strong>
					</Table.Cell>
					<Table.Cell class="w-px">{job.queue}</Table.Cell>
					<Table.Cell>
						<SystemJobProgress
							value={job.progressPercent}
							label={executionMessage(job.progressLabel, job.infoMessage, job.status)}
						/>
					</Table.Cell>
					<Table.Cell class="w-px whitespace-nowrap">{formatDateTime(job.scheduledAt)}</Table.Cell>
					<Table.Cell class="w-px text-right">
						<div class="flex justify-end gap-1">
							<IconButton
								icon={ScrollTextIcon}
								label="Show execution logs"
								disabled={loadingLogsId === job.riverJobId}
								onclick={() => onLogs(job)}
							/>
							{#if canAbortStatus(job.status)}
								<IconButton
									icon={BanIcon}
									variant="destructive"
									label="Abort job"
									disabled={abortingId === job.riverJobId}
									onclick={() => onAbort(job.riverJobId)}
								/>
							{/if}
						</div>
					</Table.Cell>
				</Table.Row>
			{:else}
				<Table.Row>
					<Table.Cell colspan={7} class="text-muted-foreground"
						>No one-shot jobs are running or scheduled.</Table.Cell
					>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
