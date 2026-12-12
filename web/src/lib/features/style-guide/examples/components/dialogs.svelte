<script lang="ts">
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Label } from '$lib/components/ui/label';
	import { Switch } from '$lib/components/ui/switch';
	import * as Sheet from '$lib/components/ui/sheet';
	import ConfirmActionButton from '$lib/components/shared/ConfirmActionButton.svelte';
	import SettingsFormModal from '$lib/components/settings/shared/SettingsFormModal.svelte';
	import Preview from '../../Preview.svelte';

	let editing = $state(false);
	let name = $state('Watchlist');
	let draft = $state('');
	let available = $state(false);
	let removed = $state(false);
</script>

<Preview>
	<Button
		disabled={removed}
		onclick={() => {
			draft = name;
			editing = true;
		}}>Edit list</Button
	>
	<Sheet.Root>
		<Sheet.Trigger>
			{#snippet child({ props })}
				<Button {...props} variant="outline">Open filters</Button>
			{/snippet}
		</Sheet.Trigger>
		<Sheet.Content>
			<Sheet.Header>
				<Sheet.Title>List filters</Sheet.Title>
				<Sheet.Description>Filter this example by availability.</Sheet.Description>
			</Sheet.Header>
			<Label class="mx-5"><Switch bind:checked={available} />Available only</Label>
			<Sheet.Footer>
				<Sheet.Close>
					{#snippet child({ props })}
						<Button {...props}>Done</Button>
					{/snippet}
				</Sheet.Close>
			</Sheet.Footer>
		</Sheet.Content>
	</Sheet.Root>
	<ConfirmActionButton
		label="Delete list"
		title="Delete list?"
		disabled={removed}
		description="This removes the sample list. Your library is unaffected."
		onConfirm={() => {
			removed = true;
		}}
	>
		Delete list
	</ConfirmActionButton>
	{#snippet controls()}
		<span role="status" class="text-sm"
			>{removed ? 'List deleted' : name} · {available ? 'Available only' : 'All titles'}</span
		>
	{/snippet}
</Preview>

{#if editing}
	<SettingsFormModal title="Edit list" onClose={() => (editing = false)}>
		<form
			class="grid gap-3"
			onsubmit={(event) => {
				event.preventDefault();
				name = draft.trim();
				editing = false;
			}}
		>
			<Label for="list-name">List name</Label>
			<Input id="list-name" bind:value={draft} required maxlength={40} />
			<Button type="submit" disabled={!draft.trim()}>Save</Button>
		</form>
	</SettingsFormModal>
{/if}

<p class="mt-5 text-sm text-muted-foreground">
	Press Escape to dismiss an overlay. Use Tab and Shift + Tab to move between controls.
</p>
