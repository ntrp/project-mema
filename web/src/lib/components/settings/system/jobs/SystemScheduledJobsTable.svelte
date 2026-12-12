<script lang="ts">
	import PauseIcon from '@lucide/svelte/icons/pause';
	import PlayIcon from '@lucide/svelte/icons/play';
	import SaveIcon from '@lucide/svelte/icons/save';
	import CalendarCheckIcon from '@lucide/svelte/icons/calendar-check-2';
	import CalendarRemoveIcon from '@lucide/svelte/icons/calendar-x-2';
	import { Badge } from '$lib/components/ui/badge';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import { Input } from '$lib/components/ui/input';
	import * as Table from '$lib/components/ui/table';
	import { formatDateTime } from '$lib/settings/dateFormat';
	import type { SystemJobSchedule } from '$lib/settings/types';
	import { createRowPulse } from '../cache/rowPulse.svelte';
	import SystemJobProgress from './SystemJobProgress.svelte';
	import {
		canAbortStatus,
		formatInterval,
		scheduleCategoryLabel,
		statusVariant
	} from './systemJobDisplay';
	interface Props {
		schedules: SystemJobSchedule[];
		updatingId?: string;
		updatingIntervalId?: string;
		runningId?: string;
		abortingId?: number;
		onPause: (schedule: SystemJobSchedule) => void;
		onResume: (schedule: SystemJobSchedule) => void;
		onRun: (schedule: SystemJobSchedule) => void;
		onSaveInterval: (schedule: SystemJobSchedule, intervalSeconds: number) => void;
		onAbort: (id: number) => void;
	}
	let {
		schedules,
		updatingId,
		updatingIntervalId,
		runningId,
		abortingId,
		onPause,
		onResume,
		onRun,
		onSaveInterval,
		onAbort
	}: Props = $props();
	const rowPulse = createRowPulse();
	function highlightNewRows() {
		rowPulse.update(schedules.map((schedule) => schedule.id));
	}
	let intervalDrafts = $state<Record<string, number>>({});
	$effect(highlightNewRows);
	function intervalDraft(schedule: SystemJobSchedule) {
		return intervalDrafts[schedule.id] ?? schedule.intervalSeconds;
	}
	function updateIntervalDraft(schedule: SystemJobSchedule, value: number) {
		intervalDrafts = { ...intervalDrafts, [schedule.id]: value };
	}
	const hasActiveRun = (schedule: SystemJobSchedule) =>
		!!schedule.activeRiverJobId && canAbortStatus(schedule.activeStatus);
	const progressValue = (schedule: SystemJobSchedule) =>
		schedule.activeStatus ? schedule.activeProgressPercent : 0;
</script>

<div class="overflow-auto rounded-md border border-border">
	<Table.Root class="min-w-full table-auto border-collapse">
		<Table.Header class="bg-card">
			<Table.Row>
				<Table.Head>Name</Table.Head>
				<Table.Head class="w-px">Status</Table.Head>
				<Table.Head class="w-px">Interval</Table.Head>
				<Table.Head>Progress</Table.Head>
				<Table.Head class="w-px">Next</Table.Head>
				<Table.Head class="w-px">Last</Table.Head>
				<Table.Head class="w-28 text-right">Actions</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each schedules as schedule (schedule.id)}
				<Table.Row class={rowPulse.classFor(schedule.id)}>
					<Table.Cell>
						<div class="flex min-w-0 items-center gap-2">
							<strong class="truncate">{schedule.name}</strong>
							<Badge variant="outline">{scheduleCategoryLabel(schedule.category)}</Badge>
							{#if schedule.historyPolicy === 'routine'}<Badge variant="outline">routine</Badge
								>{/if}
							{#if schedule.manualActionAvailable}<Badge variant="secondary">manual</Badge>{/if}
						</div>
						<span class="block truncate text-xs text-muted-foreground"
							>{schedule.description || schedule.kind}</span
						>
					</Table.Cell>
					<Table.Cell class="w-px">
						<Badge
							variant={schedule.enabled && schedule.activeStatus
								? statusVariant(schedule.activeStatus)
								: 'muted'}>{schedule.enabled ? schedule.activeStatus || 'idle' : 'disabled'}</Badge
						>
					</Table.Cell>
					<Table.Cell class="w-px">
						{#if schedule.intervalConfigurable}
							<div class="flex items-center gap-1">
								<Input
									class="w-20"
									type="number"
									min="15"
									step="15"
									value={intervalDraft(schedule)}
									aria-label={`Interval seconds for ${schedule.name}`}
									oninput={(event) =>
										updateIntervalDraft(schedule, event.currentTarget.valueAsNumber)}
								/>
								<IconButton
									icon={SaveIcon}
									label="Save interval"
									disabled={updatingIntervalId === schedule.id ||
										intervalDraft(schedule) === schedule.intervalSeconds}
									onclick={() => onSaveInterval(schedule, intervalDraft(schedule))}
								/>
							</div>
						{:else}
							{formatInterval(schedule.intervalSeconds)}
						{/if}
					</Table.Cell>
					<Table.Cell>
						<SystemJobProgress
							value={progressValue(schedule)}
							label={schedule.activeProgressLabel ||
								schedule.activeInfoMessage ||
								schedule.activeStatus ||
								'Idle'}
						/>
					</Table.Cell>
					<Table.Cell class="w-px whitespace-nowrap">
						{schedule.nextRunAt ? formatDateTime(schedule.nextRunAt) : 'Paused'}
					</Table.Cell>
					<Table.Cell class="w-px whitespace-nowrap">
						{schedule.lastCreatedAt ? formatDateTime(schedule.lastCreatedAt) : 'Never'}
					</Table.Cell>
					<Table.Cell class="w-px text-right">
						<div class="flex justify-end gap-1">
							<IconButton
								icon={PlayIcon}
								label="Run schedule now"
								disabled={runningId === schedule.id || hasActiveRun(schedule)}
								onclick={() => onRun(schedule)}
							/>
							<IconButton
								icon={schedule.enabled ? CalendarRemoveIcon : CalendarCheckIcon}
								label={schedule.enabled ? 'Disable automatic job' : 'Enable automatic job'}
								disabled={updatingId === schedule.id}
								onclick={() => (schedule.paused ? onResume(schedule) : onPause(schedule))}
							/>
							<IconButton
								icon={PauseIcon}
								label="Abort active run"
								variant="destructive"
								disabled={!schedule.activeRiverJobId || abortingId === schedule.activeRiverJobId}
								onclick={() => schedule.activeRiverJobId && onAbort(schedule.activeRiverJobId)}
							/>
						</div>
					</Table.Cell>
				</Table.Row>
			{:else}
				<Table.Row>
					<Table.Cell colspan={7} class="text-muted-foreground"
						>No fixed scheduled jobs are registered.</Table.Cell
					>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</div>
