<script lang="ts">
	import { Card } from '$lib/components/ui/card';
	import Examples from '../../Examples.svelte';
	import QualitySizeRow from '$lib/components/settings/quality/QualitySizeRow.svelte';
	import type { QualitySizeSetting } from '$lib/settings/types';
	import Trash from '@lucide/svelte/icons/trash-2';
	import * as Table from '$lib/components/ui/table';
	import { Badge } from '$lib/components/ui/badge';
	import { Checkbox } from '$lib/components/ui/checkbox';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import EmptyState from '$lib/components/shared/EmptyState.svelte';
	import { Button } from '$lib/components/ui/button';

	let quality = $state<QualitySizeSetting>({
		name: 'UHD',
		qualityId: '2160p',
		minimumSizeMbPerMinute: 150,
		preferredSizeMbPerMinute: 640,
		maximumSizeMbPerMinute: 1500,
		sortOrder: 1,
		createdAt: '',
		updatedAt: ''
	});

	const rows = ['Movies', 'Series', 'Documentaries'];
	let folders = $state(rows.map((name) => ({ name, enabled: name !== 'Series' })));
	const count = $derived(folders.filter((row) => row.enabled).length);
</script>

{#if folders.length}
	<Card class="p-2 sm:p-5">
		<Table.Root>
			<Table.Caption>Library folders · {count} of {folders.length} enabled</Table.Caption>
			<Table.Header>
				<Table.Row>
					<Table.Head scope="col">
						<Checkbox
							aria-label="Enable all folders"
							checked={count === folders.length}
							indeterminate={count > 0 && count < folders.length}
							onCheckedChange={(checked) => folders.forEach((row) => (row.enabled = checked))}
						/>
					</Table.Head>
					<Table.Head scope="col">Folder</Table.Head>
					<Table.Head scope="col">Status</Table.Head>
					<Table.Head scope="col"><span class="sr-only">Actions</span></Table.Head>
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#each folders as folder (folder.name)}
					<Table.Row>
						<Table.Cell
							><Checkbox
								aria-label={'Enable ' + folder.name}
								bind:checked={folder.enabled}
							/></Table.Cell
						>
						<Table.Head class="whitespace-normal wrap-anywhere" scope="row"
							>{folder.name}</Table.Head
						>
						<Table.Cell
							><Badge variant={folder.enabled ? 'success' : 'muted'}
								>{folder.enabled ? 'Enabled' : 'Disabled'}</Badge
							></Table.Cell
						>
						<Table.Cell class="text-right">
							<IconButton
								icon={Trash}
								label={'Delete ' + folder.name}
								variant="destructive"
								confirm={{
									title: 'Delete folder?',
									description: 'This only removes the sample row for ' + folder.name + '.'
								}}
								onclick={() => {
									folders = folders.filter((row) => row.name !== folder.name);
								}}
							/>
						</Table.Cell>
					</Table.Row>
				{/each}
			</Table.Body>
		</Table.Root>
	</Card>
{:else}
	<EmptyState title="No folders">
		<Button
			class="self-start"
			onclick={() => (folders = rows.map((name) => ({ name, enabled: true })))}
			>Restore folders</Button
		>
	</EmptyState>
{/if}

<Examples
	title="Quality limits"
	description="Adjust minimum, preferred and maximum values with the handles or enter a precise size in GiB per hour."
>
	<Table.Root
		aria-label="Quality size limits"
		class="table-fixed max-sm:block max-sm:[&_thead]:sr-only max-sm:[&_tbody]:block"
	>
		<Table.Header>
			<Table.Row>
				<Table.Head scope="col" class="w-[18%]">Quality</Table.Head>
				<Table.Head scope="col">Size limit</Table.Head>
			</Table.Row>
		</Table.Header>
		<Table.Body>
			<QualitySizeRow {quality} onChange={(next) => (quality = next)} />
		</Table.Body>
	</Table.Root>
</Examples>
