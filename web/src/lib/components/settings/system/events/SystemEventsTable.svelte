<script lang="ts">
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import * as Table from '$lib/components/ui/table';
	import { formatDateTimeWithSeconds } from '$lib/settings/dateFormat';
	import type { SystemEvent } from '$lib/settings/types';
	import { createRowPulse } from '../cache/rowPulse.svelte';
	import SystemEventSeverityIcon from './SystemEventSeverityIcon.svelte';
	import SystemLogAttributesButton from '../logs/SystemLogAttributesButton.svelte';

	interface Props {
		events: SystemEvent[];
		loading: boolean;
		hasMore: boolean;
		loadingMore: boolean;
		deletingId?: string;
		onDelete: (id: string) => void;
		onLoadMore: () => void;
	}

	let { events, loading, hasMore, loadingMore, deletingId, onDelete, onLoadMore }: Props = $props();
	const rowPulse = createRowPulse();
	function highlightNewRows() {
		rowPulse.update(events.map((event) => event.id));
	}
	$effect(highlightNewRows);

	function hasData(event: SystemEvent) {
		return Object.keys(event.data ?? {}).length > 0;
	}

	function errorText(event: SystemEvent) {
		const error = event.data?.error;
		if (typeof error === 'string') {
			return error;
		}
		const message = event.data?.message;
		return event.severity === 'error' && typeof message === 'string' ? message : '';
	}

	function handleScroll(event: Event) {
		const target = event.currentTarget as unknown as {
			scrollHeight: number;
			scrollTop: number;
			clientHeight: number;
		};
		const remaining = target.scrollHeight - target.scrollTop - target.clientHeight;
		if (remaining < 160 && hasMore && !loadingMore && !loading) {
			onLoadMore();
		}
	}
</script>

<div class="min-h-0 overflow-auto rounded-md border border-border" onscroll={handleScroll}>
	<Table.Root class="min-w-full table-auto border-collapse">
		<Table.Header class="sticky top-0 bg-card">
			<Table.Row>
				<Table.Head class="w-px whitespace-nowrap">Time</Table.Head>
				<Table.Head class="w-px whitespace-nowrap">Severity</Table.Head>
				<Table.Head class="w-px whitespace-nowrap">Category</Table.Head>
				<Table.Head>Message</Table.Head>
				<Table.Head>Error</Table.Head>
				<Table.Head class="w-px"><span class="sr-only">Actions</span></Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each events as event (event.id)}
				<Table.Row class={rowPulse.classFor(event.id)}>
					<Table.Cell class="whitespace-nowrap py-1.5"
						>{formatDateTimeWithSeconds(event.createdAt)}</Table.Cell
					>
					<Table.Cell class="py-1.5"
						><SystemEventSeverityIcon severity={event.severity} /></Table.Cell
					>
					<Table.Cell class="whitespace-nowrap py-1.5">{event.category}</Table.Cell>
					<Table.Cell class="max-w-96 py-1.5">
						<span class="block truncate">{event.message}</span>
					</Table.Cell>
					<Table.Cell class="max-w-80 py-1.5">
						<span class="block truncate text-muted-foreground">{errorText(event)}</span>
					</Table.Cell>
					<Table.Cell class="w-px py-1.5">
						<div class="flex items-center justify-end gap-1">
							{#if hasData(event)}
								<SystemLogAttributesButton attributes={event.data} />
							{/if}
							<IconButton
								label={`Delete event ${event.message}`}
								icon={TrashIcon}
								variant="destructive"
								disabled={deletingId === event.id}
								confirm={{
									title: 'Delete system event',
									description: `Delete system event "${event.message}"?`,
									confirmLabel: 'Delete event'
								}}
								onclick={() => onDelete(event.id)}
							/>
						</div>
					</Table.Cell>
				</Table.Row>
			{:else}
				<Table.Row>
					<Table.Cell colspan={6}>
						{loading ? 'Loading events' : 'No events match the selected severity.'}
					</Table.Cell>
				</Table.Row>
			{/each}
			{#if loadingMore}
				<Table.Row>
					<Table.Cell colspan={6}>Loading more events</Table.Cell>
				</Table.Row>
			{/if}
		</Table.Body>
	</Table.Root>
</div>
