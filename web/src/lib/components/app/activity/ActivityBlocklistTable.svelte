<script lang="ts">
	import RefreshCwIcon from '@lucide/svelte/icons/refresh-cw';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import { Badge } from '$lib/components/ui/badge';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import ConfirmActionButton from '$lib/components/shared/ConfirmActionButton.svelte';
	import { Card } from '$lib/components/ui/card';

	import * as Table from '$lib/components/ui/table';

	import type { ReleaseBlocklistItem } from '$lib/settings/types';

	interface Props {
		items: ReleaseBlocklistItem[];
		canManage: boolean;
		deletingId?: string;
		clearing?: boolean;
		onDelete: (_item: ReleaseBlocklistItem) => void;
		onClear: () => void;
	}

	let { items, canManage, deletingId, clearing = false, onDelete, onClear }: Props = $props();
	function protocolLabel(protocol: string) {
		if (protocol === 'usenet') return 'Usenet';
		if (protocol === 'torrent') return 'Torrent';
		return '-';
	}

	function displayText(value?: string) {
		const trimmed = value?.trim();
		return trimmed ? trimmed : '-';
	}
</script>

<Card class="overflow-hidden p-0">
	{#if canManage}
		<div class="flex justify-end border-b border-border px-3 py-2.5">
			<ConfirmActionButton
				label={clearing ? 'Clearing' : 'Clear all'}
				title="Clear blocklist"
				description="Remove every release from the blocklist?"
				size="sm"
				confirmLabel="Clear all"
				confirmingLabel="Clearing"
				disabled={clearing}
				onConfirm={onClear}
			>
				{#if clearing}<RefreshCwIcon
						class="motion-safe:animate-spin"
						aria-hidden="true"
					/>{:else}<TrashIcon aria-hidden="true" />{/if}
				{clearing ? 'Clearing' : 'Clear all'}
			</ConfirmActionButton>
		</div>
	{/if}
	<Table.Root
		aria-label="Release blocklist"
		class="[&_td]:whitespace-nowrap [&_th]:whitespace-nowrap"
	>
		<Table.Header>
			<Table.Row>
				<Table.Head>Protocol</Table.Head>
				<Table.Head class="min-w-70 whitespace-normal">Release</Table.Head>
				<Table.Head>Media</Table.Head>
				<Table.Head>Indexer</Table.Head>
				<Table.Head>Client</Table.Head>
				<Table.Head>Reason</Table.Head>
				<Table.Head>Expires</Table.Head>
				{#if canManage}
					<Table.Head class="text-right">Actions</Table.Head>
				{/if}
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each items as block (block.id)}
				<Table.Row>
					<Table.Cell>
						<Badge
							variant={block.indexerProtocol === 'usenet'
								? 'info'
								: block.indexerProtocol === 'torrent'
									? 'success'
									: 'muted'}
						>
							{protocolLabel(block.indexerProtocol)}
						</Badge>
					</Table.Cell>
					<Table.Cell class="max-w-120 whitespace-normal">
						<strong>{block.releaseTitle}</strong>
					</Table.Cell>
					<Table.Cell>{block.mediaTitle}</Table.Cell>
					<Table.Cell>{block.indexerName}</Table.Cell>
					<Table.Cell>{displayText(block.downloadClientName)}</Table.Cell>
					<Table.Cell class="max-w-80 whitespace-normal">{block.reason}</Table.Cell>
					<Table.Cell
						>{block.expiresAt ? new Date(block.expiresAt).toLocaleString() : '-'}</Table.Cell
					>
					{#if canManage}
						<Table.Cell class="text-right">
							<IconButton
								icon={deletingId === block.id ? RefreshCwIcon : TrashIcon}
								variant="destructive"
								label={`Remove ${block.releaseTitle} from blocklist`}
								tooltip="Remove blocklist entry"
								disabled={deletingId === block.id || clearing}
								confirm={{
									title: 'Remove blocklist entry',
									description: `Remove ${block.releaseTitle} from the release blocklist?`,
									confirmLabel: 'Remove',
									confirmingLabel: 'Removing'
								}}
								onclick={() => onDelete(block)}
							/>
						</Table.Cell>
					{/if}
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</Card>
