<script lang="ts">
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
		<FolderIcon
			class="size-4 shrink-0 fill-amber-400/25 text-amber-600 dark:text-amber-400"
			aria-hidden="true"
		/>
		<input
			{@attach editName}
			class="h-7 w-full min-w-0 rounded-sm border border-input bg-background px-2 text-sm focus-visible:outline-2 focus-visible:outline-ring"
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
	{#if error}<p id={errorId} role="alert" class="mt-1 text-xs text-destructive">{error}</p>{/if}
</form>
