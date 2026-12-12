<script lang="ts">
	import LoaderCircleIcon from '@lucide/svelte/icons/loader-circle';
	import PlusIcon from '@lucide/svelte/icons/plus';
	import { Button, type ButtonSize } from '$lib/components/ui/button';

	interface Props {
		label: string;
		'aria-label'?: string;
		onclick?: () => void;
		href?: string;
		adding?: boolean;
		disabled?: boolean;
		class?: string;
		size?: ButtonSize;
	}

	let {
		label,
		'aria-label': accessibleName,
		onclick,
		href,
		adding = false,
		disabled = false,
		class: className,
		size
	}: Props = $props();
</script>

<Button
	{href}
	{size}
	class={className}
	disabled={disabled || adding}
	aria-label={adding ? 'Working' : accessibleName}
	aria-busy={adding}
	onclick={(event) => {
		event.stopPropagation();
		onclick?.();
	}}
>
	{#if adding}
		<LoaderCircleIcon class="animate-spin" aria-hidden="true" />
	{:else}
		<PlusIcon aria-hidden="true" />
	{/if}
	<span>{adding ? 'Working' : label}</span>
</Button>
