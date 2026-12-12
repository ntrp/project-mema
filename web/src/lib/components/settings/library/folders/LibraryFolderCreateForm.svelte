<script lang="ts">
	import Notice from '$lib/components/shared/feedback/Notice.svelte';
	import { Input } from '$lib/components/ui/input';
	import CheckIcon from '@lucide/svelte/icons/check';
	import FolderIcon from '@lucide/svelte/icons/folder';
	import { Button } from '$lib/components/ui/button';

	interface Props {
		name: string;
		creating: boolean;
		error: string;
		onCreate: () => void;
		onCancel: () => void;
	}

	let { name = $bindable(), creating, error, onCreate, onCancel }: Props = $props();
	const errorId = $props.id();

	function editName(input: HTMLInputElement) {
		input.focus();
		input.select();
	}

	function cancel(event: KeyboardEvent) {
		if (event.key !== 'Escape' || event.isComposing) return;
		event.preventDefault();
		event.stopPropagation();
		onCancel();
	}
</script>

<form
	class="min-w-0 px-1.5 py-0.5"
	aria-busy={creating}
	onsubmit={(event) => {
		event.preventDefault();
		if (!creating && name.trim()) onCreate();
	}}
>
	<div class="flex min-w-0 items-center gap-2">
		<FolderIcon class="size-4 shrink-0 fill-warning/25 text-warning" aria-hidden="true" />
		<Input
			{@attach editName}
			class="h-8 rounded-sm px-2"
			aria-label="New folder name"
			aria-invalid={!!error}
			aria-describedby={error ? errorId : undefined}
			bind:value={name}
			maxlength={255}
			readonly={creating}
			onkeydown={cancel}
		/>
		<Button
			type="submit"
			size="icon-sm"
			aria-label="Save new folder"
			onkeydown={cancel}
			disabled={!name.trim() || creating}
		>
			<CheckIcon aria-hidden="true" />
		</Button>
	</div>
	{#if error}<div id={errorId}><Notice class="mt-1 p-2 text-xs">{error}</Notice></div>{/if}
</form>
