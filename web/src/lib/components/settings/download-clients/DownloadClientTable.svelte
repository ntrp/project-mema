<script lang="ts">
	import { Card } from '$lib/components/ui/card';
	import { Badge } from '$lib/components/ui/badge';
	import * as Table from '$lib/components/ui/table';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import type { DownloadClient } from '$lib/settings/types';

	interface Props {
		clients: DownloadClient[];
		onEdit: (_client: DownloadClient) => void;
		onDelete: (_id: string) => void | Promise<void>;
	}

	let { clients, onEdit, onDelete }: Props = $props();
</script>

<Card class="p-0" aria-label="Download clients">
	<Table.Root>
		<Table.Header>
			<Table.Row>
				<Table.Head>Name</Table.Head>
				<Table.Head>Protocol</Table.Head>
				<Table.Head>Type</Table.Head>
				<Table.Head>Base URL</Table.Head>
				<Table.Head>Priority</Table.Head>
				<Table.Head class="text-right">Actions</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			{#each clients as item (item.id)}
				<Table.Row>
					<Table.Cell>{item.name}</Table.Cell>
					<Table.Cell>
						<Badge variant="outline" class="uppercase">{item.protocol}</Badge>
					</Table.Cell>
					<Table.Cell>{item.type}</Table.Cell>
					<Table.Cell class="max-w-[320px] truncate">{item.baseUrl}</Table.Cell>
					<Table.Cell>{item.priority}</Table.Cell>
					<Table.Cell>
						<div class="flex justify-end gap-2">
							<IconButton
								label={`Edit ${item.name}`}
								icon={PencilIcon}
								onclick={() => onEdit(item)}
							/>
							<IconButton
								label={`Delete ${item.name}`}
								icon={TrashIcon}
								variant="destructive"
								confirm={{
									title: 'Delete download client',
									description: `Delete download client "${item.name}"?`,
									confirmLabel: 'Delete client'
								}}
								onclick={() => onDelete(item.id)}
							/>
						</div>
					</Table.Cell>
				</Table.Row>
			{:else}
				<Table.Row>
					<Table.Cell colspan={6} class="py-8 text-center text-muted-foreground">
						No download clients configured
					</Table.Cell>
				</Table.Row>
			{/each}
		</Table.Body>
	</Table.Root>
</Card>
