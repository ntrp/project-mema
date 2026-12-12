<script lang="ts">
	import ArchiveRestoreIcon from '@lucide/svelte/icons/archive-restore';
	import { Button } from '$lib/components/ui/button';
	import * as Dialog from '$lib/components/ui/dialog';
	import RestoreDialog from './RestoreDialog.svelte';

	let { disabled = false }: { disabled?: boolean } = $props();
	let open = $state(false);
</script>

<Dialog.Root bind:open>
	<Dialog.Trigger {disabled}>
		{#snippet child({ props })}
			<Button {...props} variant="outline">
				<ArchiveRestoreIcon aria-hidden="true" /> Restore backup
			</Button>
		{/snippet}
	</Dialog.Trigger>
	{#if open}
		<RestoreDialog />
	{/if}
</Dialog.Root>
