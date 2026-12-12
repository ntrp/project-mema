<script lang="ts">
	import * as Tooltip from '$lib/components/ui/tooltip';
	import AddButton from '$lib/components/shared/actions/AddButton.svelte';
	import IconButton from '$lib/components/shared/actions/IconButton.svelte';
	import Choice from '$lib/components/shared/fields/Choice.svelte';
	import TrashIcon from '@lucide/svelte/icons/trash-2';
	import { Input } from '$lib/components/ui/input';
	import * as Table from '$lib/components/ui/table';
	import type { SubtitleProviderForm } from '$lib/settings/types';

	type MockRows = NonNullable<SubtitleProviderForm['mockSubtitles']>;
	type MockRow = MockRows[number];

	interface Props {
		rows: MockRows;
		onChange: (_rows: MockRows) => void;
	}

	let { rows, onChange }: Props = $props();

	function addRow() {
		onChange([...rows, { title: '', languageId: 'english', format: 'subrip' }]);
	}

	function updateRow(index: number, value: Partial<MockRow>) {
		onChange(rows.map((row, rowIndex) => (rowIndex === index ? { ...row, ...value } : row)));
	}

	function removeRow(index: number) {
		onChange(rows.filter((_, rowIndex) => rowIndex !== index));
	}
</script>

<div class="grid gap-2">
	<div class="flex items-center justify-between gap-3">
		<span class="text-sm font-bold text-muted-foreground">Mock subtitles</span>
		<AddButton label="Add row" aria-label="Add row to mock subtitles" size="sm" onclick={addRow} />
	</div>
	<Tooltip.Provider
		><Table.Root aria-label="Mock subtitles" class="min-w-140 table-fixed">
			<Table.Header>
				<Table.Row>
					<Table.Head class="text-left">Title</Table.Head>
					<Table.Head class="w-40 text-left">Language</Table.Head>
					<Table.Head class="w-32 text-left">Format</Table.Head>
					<Table.Head class="w-12 text-right"><span class="sr-only">Actions</span></Table.Head>
				</Table.Row>
			</Table.Header>
			<Table.Body>
				{#each rows as row, index (index)}
					<Table.Row>
						<Table.Cell>
							<Input
								value={row.title}
								required
								maxlength={500}
								aria-label={`Mock subtitle title ${index + 1}`}
								oninput={(event) => updateRow(index, { title: event.currentTarget.value })}
							/>
						</Table.Cell>
						<Table.Cell>
							<Input
								value={row.languageId}
								required
								maxlength={100}
								aria-label={`Mock subtitle language ${index + 1}`}
								oninput={(event) => updateRow(index, { languageId: event.currentTarget.value })}
							/>
						</Table.Cell>
						<Table.Cell>
							<Choice
								label={`Mock subtitle format ${index + 1}`}
								options={[
									{ value: 'subrip', label: 'SubRip' },
									{ value: 'vtt', label: 'VTT' },
									{ value: 'ass', label: 'ASS' },
									{ value: 'ssa', label: 'SSA' }
								]}
								value={row.format}
								onValueChange={(format) => updateRow(index, { format })}
							/>
						</Table.Cell>
						<Table.Cell class="text-right">
							<IconButton
								variant="ghost"
								icon={TrashIcon}
								label={`Remove mock subtitle ${row.title || index + 1}`}
								onclick={() => removeRow(index)}
							/>
						</Table.Cell>
					</Table.Row>
				{:else}
					<Table.Row>
						<Table.Cell colspan={4} class="py-6 text-center text-muted-foreground">
							No mock subtitles configured.
						</Table.Cell>
					</Table.Row>
				{/each}
			</Table.Body>
		</Table.Root></Tooltip.Provider
	>
</div>
